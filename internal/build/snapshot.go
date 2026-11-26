package build

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/lsy223622/BloGo/internal/config"
)

type Snapshot struct {
	Root, Fingerprint string
	Config            *config.Config
}

func (s *Snapshot) Close() error { return os.RemoveAll(s.Root) }

// The executable digest changes when builder code or dependencies change. It is
// cached per process and is part of every input fingerprint, including watchers.
var executableDigest = sync.OnceValues(func() (string, error) {
	file, err := os.Executable()
	if err != nil {
		return "", err
	}
	f, err := os.Open(file)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
})

type inputGroup struct {
	label, root string
	allowed     func(string) bool
}

func inputGroups(c *config.Config) []inputGroup {
	return []inputGroup{
		{"content", c.Paths.Source, func(file string) bool {
			return file == "site.yaml" || (strings.HasPrefix(file, "assets/") && staticAllowed(file)) || (strings.HasPrefix(file, "posts/") && path.Ext(file) == ".md") || (strings.HasPrefix(file, "pages/") && (path.Ext(file) == ".md" || path.Ext(file) == ".html"))
		}},
		{"templates", c.Paths.Templates, func(file string) bool { return path.Ext(file) == ".html" || path.Ext(file) == ".tmpl" }},
		{"static", c.Paths.Static, staticAllowed},
	}
}

func Scan(c *config.Config, preview bool) (string, error) {
	hashes, err := collectInputHashes(c)
	if err != nil {
		return "", err
	}
	return fingerprintFromHashes(hashes, preview)
}

func hashConfigFile(file string, expected [32]byte) ([32]byte, error) {
	info, err := os.Lstat(file)
	if err != nil {
		return [32]byte{}, err
	}
	if !info.Mode().IsRegular() {
		return [32]byte{}, fmt.Errorf("%s: expected ordinary input file", file)
	}
	root, err := os.OpenRoot(filepath.Dir(file))
	if err != nil {
		return [32]byte{}, err
	}
	defer root.Close()
	f, err := root.Open(filepath.Base(file))
	if err != nil {
		return [32]byte{}, err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return [32]byte{}, err
	}
	var sum [32]byte
	copy(sum[:], h.Sum(nil))
	if sum != expected {
		return [32]byte{}, fmt.Errorf("configuration changed since load; reload before scanning")
	}
	return sum, nil
}

func collectInputHashes(c *config.Config) (map[string][32]byte, error) {
	hashes := map[string][32]byte{}
	for _, group := range inputGroups(c) {
		tree, err := hashTree(group.root, group.allowed)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", group.label, err)
		}
		for name, sum := range tree {
			hashes[group.label+"/"+name] = sum
		}
	}
	sum, err := hashConfigFile(c.FilePath(), c.FileDigest())
	if err != nil {
		return nil, err
	}
	hashes["config.yaml"] = sum
	return hashes, nil
}

func fingerprintFromHashes(hashes map[string][32]byte, preview bool) (string, error) {
	version, err := executableDigest()
	if err != nil {
		return "", err
	}
	keys := make([]string, 0, len(hashes))
	for k := range hashes {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	h := sha256.New()
	fmt.Fprintf(h, "builder\x00%s\x00preview\x00%s\x00", version, strconv.FormatBool(preview))
	for _, name := range keys {
		fmt.Fprintf(h, "%s\x00%x\x00", name, hashes[name])
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

func copyStreamFile(srcRoot *os.Root, srcName, dstRoot, dstRel string) error {
	src, err := srcRoot.Open(srcName)
	if err != nil {
		return err
	}
	defer src.Close()
	dst := filepath.Join(dstRoot, filepath.FromSlash(dstRel))
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, src); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func CreateSnapshot(c *config.Config, parent, expected string, preview bool) (*Snapshot, error) {
	hashes, err := collectInputHashes(c)
	if err != nil {
		return nil, err
	}
	actual, err := fingerprintFromHashes(hashes, preview)
	if err != nil {
		return nil, err
	}
	if actual != expected {
		return nil, fmt.Errorf("input changed before snapshot")
	}
	if err = os.MkdirAll(parent, 0755); err != nil {
		return nil, err
	}
	root, err := os.MkdirTemp(parent, "snapshot-")
	if err != nil {
		return nil, err
	}
	success := false
	defer func() {
		if !success {
			_ = os.RemoveAll(root)
		}
	}()
	for _, group := range []string{"content", "templates", "static"} {
		if err = os.MkdirAll(filepath.Join(root, group), 0755); err != nil {
			return nil, err
		}
	}
	for _, group := range inputGroups(c) {
		if err := walkTree(group.root, group.allowed, func(r *os.Root, file string) error {
			return copyStreamFile(r, file, root, group.label+"/"+file)
		}); err != nil {
			return nil, fmt.Errorf("%s: %w", group.label, err)
		}
	}
	cfgRoot, err := os.OpenRoot(filepath.Dir(c.FilePath()))
	if err != nil {
		return nil, err
	}
	err = copyStreamFile(cfgRoot, filepath.Base(c.FilePath()), root, "config.yaml")
	cfgRoot.Close()
	if err != nil {
		return nil, err
	}
	copyHashes, err := hashTree(root, func(string) bool { return true })
	if err != nil {
		return nil, err
	}
	copied, err := fingerprintFromHashes(copyHashes, preview)
	if err != nil {
		return nil, err
	}
	if copied != expected {
		return nil, fmt.Errorf("snapshot fingerprint mismatch")
	}
	cloned := *c
	cloned.Paths.Source = filepath.Join(root, "content")
	cloned.Paths.Templates = filepath.Join(root, "templates")
	cloned.Paths.Static = filepath.Join(root, "static")
	cloned.Paths.Taxonomies = filepath.Join(root, "content/site.yaml")
	cloned.Paths.Assets = filepath.Join(root, "content/assets")
	if err = os.MkdirAll(cloned.Paths.Assets, 0755); err != nil {
		return nil, err
	}
	settings, err := config.LoadContentSettings(cloned.Paths.Taxonomies)
	if err != nil {
		return nil, err
	}
	cloned.ApplyContentSettings(settings)
	success = true
	return &Snapshot{Root: root, Fingerprint: copied, Config: &cloned}, nil
}
