package render

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/lsy223622/BloGo/internal/config"
	"github.com/lsy223622/BloGo/internal/content"
	"github.com/lsy223622/BloGo/internal/markdown"
	"github.com/lsy223622/BloGo/internal/site"
	"github.com/tdewolff/minify/v2"
	minihtml "github.com/tdewolff/minify/v2/html"
	"golang.org/x/net/html"
)

var standaloneTrackingTemplate = template.Must(template.New("tracking").Parse(`<script src="{{.Src}}" data-page-id="{{.ID}}" data-site-timezone="{{.Timezone}}" defer></script>`))

type Renderer struct {
	config     *config.Config
	templates  *template.Template
	prepared   map[string]markdown.Result
	pages      []*site.Page
	tax        *content.Taxonomies
	assets     map[string]string
	aboutPage  *site.Page
	linksPage  *site.Page
	categories []site.Term
	tags       []site.Term
	recent     []*content.ContentItem
}

func (r *Renderer) Prepared() map[string]markdown.Result { return r.prepared }
type view struct {
	Site                                  config.Site
	Extra                                 map[string]any
	Page                                  *site.Page
	Body                                  template.HTML
	Summary, Canonical                    string
	TOC                                   []markdown.Heading
	Categories, Tags                      []site.Term
	Recent                                []*content.ContentItem
	Assets                                map[string]string
	AboutURL, LinksURL                    string
	Mermaid, Math                         bool
	Logo, Favicon                         string
	StatsEnabled                          bool
	DocumentTitle, MetaTitle, Description string
	StructuredData                        template.JS
}

func New(c *config.Config, pages []*site.Page, tax *content.Taxonomies, assets map[string]string) (*Renderer, error) {
	r := &Renderer{config: c, pages: pages, tax: tax, assets: assets, prepared: map[string]markdown.Result{}}
	for _, p := range pages {
		if p.Content == nil {
			continue
		}
		item := p.Content
		result := markdown.Result{HTML: item.Body, Summary: item.Meta.Summary}
		if item.Format == content.Markdown {
			var err error
			result, err = markdown.Convert(item.Body, item.Meta.Summary, c.Build.SummaryMaxChars)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", item.SourcePath, err)
			}
		}
		r.prepared[item.ID] = result
	}
	for _, page := range pages {
		switch {
		case page.ID == "page:about":
			r.aboutPage = page
		case page.ID == "page:links":
			r.linksPage = page
		case page.Kind == "category":
			r.categories = append(r.categories, site.Term{ID: strings.TrimPrefix(page.ID, "category:"), Name: page.Title, URL: page.URL})
		case page.ID == "tags":
			r.tags = page.Terms
		case page.ID == "updates":
			r.recent = page.Items[:min(5, len(page.Items))]
		}
	}
	funcs := template.FuncMap{
		"obfuscateEmail": func(address string) string {
			encoded := []byte(address)
			for i := range encoded {
				encoded[i] ^= 0xa7
			}
			return base64.StdEncoding.EncodeToString(encoded)
		},
		"date": func(t *time.Time) string {
			if t == nil {
				return ""
			}
			return t.Format("2006-01-02")
		},
		"summary": func(item *content.ContentItem) string { return r.prepared[item.ID].Summary },
		"cover":   func(item *content.ContentItem) string { cover, _ := item.Meta.Extra["cover"].(string); return cover },
		"isSVG":   func(p string) bool { return strings.HasSuffix(strings.ToLower(p), ".svg") },
		"category": func(id string) string {
			if tax == nil {
				return id
			}
			return tax.Categories[id].Name
		},
		"tag": func(id string) string {
			if tax == nil {
				return id
			}
			return tax.Tags[id].Name
		},
		"countable": func(item *content.ContentItem) bool {
			return c.Stats.Enabled && item.Stats && item.Status == content.Public
		},
		"navCurrent": func(p *site.Page, target string) bool {
			if target == "/" {
				return p.ID == "home" || strings.HasPrefix(p.ID, "home:page:") || p.Kind == "post"
			}
			return strings.HasPrefix(p.URL, target)
		},
	}
	t := template.New("blog").Funcs(funcs)
	// Compact the template shell before inserting trusted author bodies. Register
	// only HTML so inline script/style text is kept byte-for-byte.
	compact := minify.New()
	compact.Add("text/html", &minihtml.Minifier{KeepComments: true, KeepDocumentTags: true, KeepEndTags: true, KeepQuotes: true, TemplateDelims: minihtml.GoTemplateDelims})
	err := fs.WalkDir(os.DirFS(c.Paths.Templates), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("template symlink: %s", p)
		}
		if filepath.Ext(p) != ".html" && filepath.Ext(p) != ".tmpl" {
			return fmt.Errorf("unsupported template: %s", p)
		}
		data, err := os.ReadFile(filepath.Join(c.Paths.Templates, filepath.FromSlash(p)))
		if err != nil {
			return err
		}
		data, err = compact.Bytes("text/html", data)
		if err != nil {
			return err
		}
		_, err = t.New(p).Parse(string(data))
		return err
	})
	if err != nil {
		return nil, err
	}
	if t.Lookup("page") == nil {
		return nil, fmt.Errorf("templates must define page")
	}
	r.templates = t
	return r, nil
}

func (r *Renderer) Render(p *site.Page) ([]byte, error) {
	if p.Content != nil && p.Content.Layout == "standalone" {
		script := ""
		if r.config.Stats.Enabled && p.StatsEnabled && p.Visibility != content.Draft && r.assets["stats.js"] != "" {
			var b bytes.Buffer
			if err := standaloneTrackingTemplate.Execute(&b, struct{ Src, ID, Timezone string }{r.assets["stats.js"], p.ID, r.config.Site.Timezone}); err != nil {
				return nil, err
			}
			script = b.String()
		}
		return PrepareStandalone(p.Content.Body, p.NoIndex, script)
	}
	v := view{Site: r.config.Site, Extra: r.config.Extra, Page: p, Canonical: strings.TrimRight(r.config.Site.BaseURL, "/") + p.URL, Assets: r.assets}
	v.StatsEnabled = r.config.Stats.Enabled
	if r.config.Content != nil {
		v.Logo, v.Favicon = r.config.Content.Logo, r.config.Content.Favicon
	}
	if p.Content != nil {
		body := r.prepared[p.ID]
		v.Body = template.HTML(body.HTML)
		v.Summary = body.Summary
		v.TOC = body.TOC
		v.Mermaid = body.Mermaid
		v.Math = hasMath(body.HTML)
	}
	if err := r.metadata(&v); err != nil {
		return nil, err
	}
	if r.aboutPage != nil && r.aboutPage.Visibility == content.Public {
		v.AboutURL = r.aboutPage.URL
	}
	if r.linksPage != nil && r.linksPage.Visibility == content.Public {
		v.LinksURL = r.linksPage.URL
	}
	v.Categories = r.categories
	v.Tags = r.tags
	v.Recent = r.recent
	var b bytes.Buffer
	if err := r.templates.ExecuteTemplate(&b, "page", v); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func hasMath(body string) bool {
	z := html.NewTokenizer(strings.NewReader(body))
	for kind := z.Next(); kind != html.ErrorToken; kind = z.Next() {
		if kind != html.StartTagToken && kind != html.SelfClosingTagToken {
			continue
		}
		for _, attr := range z.Token().Attr {
			if attr.Key != "class" {
				continue
			}
			for _, class := range strings.Fields(attr.Val) {
				if class == "math-inline" || class == "math-block" {
					return true
				}
			}
		}
	}
	return false
}
