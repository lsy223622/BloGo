# 内容结构、路由与订阅

BloGo 把内容分成「文章（Posts）」、「独立页面（Pages）」和「附件资源（Assets）」三类，全部存放在 `content/` 目录下，构建时会统一校验并生成稳定的 URL、归档、重定向和订阅源。

## 目录与内容身份

- `content/posts/*.md`：博客文章，参与时间线列表、上一篇/下一篇、归档、分类、标签与全文订阅。
- `content/pages/*.md` / `*.html`：独立页面（如 `/about/`、`/links/` 或自定义 HTML 页），支持子目录嵌套（例如 `content/pages/notes/setup.md` 默认生成 `/notes/setup/`）。
- `content/assets/*`：随文章发布的图片或附件，`content/assets/a/b.png` 对外地址固定为 `/media/a/b.png`。

每篇内容都有一个稳定身份（`id`）：

- 如果你在 Front Matter 里省略 `id`，它会自动取解析后的 `slug`；程序内部会加上 `post:` 或 `page:` 前缀来区分文章和页面。
- **修改 `slug` 或 `permalink` 时，只要保持 `id` 不变**，旧地址的 301 跳转、订阅 GUID 以及历史阅读量统计就会继续无缝衔接。
- 文章排序与发布时间检查只看 Front Matter 里的 `published` 和 `updated`（精确到所配置的时区），**完全不读取文件修改时间（mtime）**，避免跨设备同步或 Git checkout 打乱时间线。

### 排序与列表分页

- 首页 `/posts/`（以及分类、标签、归档列表）按 `published` **倒序**排列；“更新”列表 `/updates/` 按 `updated` **倒序**排列；时间相同时按 `id` 升序保证顺序绝对稳定。
- 上一篇 / 下一篇导航按 `public` 文章的发布时间顺序建立。
- 列表第一页使用基础路径（例如 `/`、`/tags/esp32/`），第 2 页起使用 `page/2/`、 `page/3/`（例如 `/page/2/`、`/tags/esp32/page/2/`）。

## 三种可见性状态

| 状态 | 正式构建能否直接访问 | 公共列表、分类、标签、归档 | RSS / Atom 订阅 | Sitemap | 本地 `dev` 预览 |
| --- | --- | --- | --- | --- | --- |
| `public` | 可以 | 仅 `public` 文章进入 | 仅 `public` 文章（且发布时间不晚于构建时间） | 包含 `public` 文章与页面 | 包含 |
| `unlisted` | 可以（普通模板自带 `noindex`） | 不进入 | 不进入 | 不进入 | 包含 |
| `draft` | 不生成文件 | 不进入 | 不进入 | 不进入 | 包含（首页可见，禁用统计采集） |

> [!TIP]
> 独立 HTML 页面若设为 `status: unlisted` 且使用 `layout: standalone`，由于程序不会改写完整文档结构，记得自己在 `<head>` 中加上 `<meta name="robots" content="noindex">`。

## 分类与标签规则

分类和标签都遵循「**稳定 ASCII ID + 自由展示名**」的设计，在 `content/site.yaml` 中集中声明后在文章里引用 ID：

1. **交集生效**：文章里填写的 `categories` 和 `tags` 只会保留在 `site.yaml` 中已配置的项并去重。
2. **未配置分类不阻断发布**：如果文章没填分类，或者填了未在 `site.yaml` 定义的分类，文章依然会正常生成（视为无分类文章），不会导致构建失败。
3. **支持多级分类聚合**：如果子分类 `hardware` 的 `parent` 指向 `tech`，发表在 `hardware` 下的文章也会自动出现在 `tech` 列表中，且按文章 ID 自动去重。
4. **公共入口只展示有 `public` 文章的项**：左侧分类导航、`/tags/` 标签云和归档只统计 `public` 文章；从未被使用的配置项不会出现。如果某个已配置标签只被 `unlisted` 或 `draft` 文章使用，它在文章底部会显示为不可点击的纯文本，而不会生成带死链的标签页。
5. **改名不换链接**：你在 `site.yaml` 中修改分类/标签的展示名或调整层级关系，都不会改变它们的 URL（`/categories/<id>/`、`/tags/<id>/`）和内部身份。

## 规范 URL 与重定向

BloGo 的页面链接采用**带尾斜杠的目录式规范 URL**（不带 `.html`）：

- 访问不带尾斜杠的路径（如 `/posts/hello`）或 `/index.html` 路径时，Go 服务会自动返回 **301 永久重定向**到规范 URL，并原样保留 `?query` 查询参数。
- 未知路径与 `/404/` 返回真正的 **404** 状态码。
- 所有本地静态文件优先由 `static/` 和 `content/assets/` 映射提供，私有运行目录与路径穿越请求会被直接拒绝。

## 别名通配符

在迁移旧博客（例如评论分页、旧式链接后缀）时，可以在文章 Front Matter 的 `aliases` 中同时填写**精确路径**和**通配模式**，它们都会 301 跳转到该文章当前的规范 URL：

```yaml
aliases:
  - /legacy/example/
  - /legacy/example/replies-*
  - /old/*/entry-*/
```

通配规则遵循以下约定：

- **单段匹配**：`*` 匹配单个路径段内的零个或多个字符（不会跨过 `/`）。例如 `/legacy/example/replies-*` 可以匹配 `/legacy/example/replies-` 和 `/legacy/example/replies-27`，但不会匹配 `/legacy/example/replies-27/sub`。
- **整路径与尾斜杠精确匹配**：带尾斜杠的规则（如 `/old/*/entry-*/`）只匹配同样带尾斜杠的请求。仅填写精确别名不会自动衍生任何通配规则。
- **确定性优先级**：
  1. 正常公开页面、静态文件、系统入口（如 `/rss.xml`、`/sitemap.xml`、`/api/events`）和**精确别名**始终优先。
  2. 多个通配规则同时命中时，先按**固定字符（非 `*` 字符）数量由多到少**匹配；固定字符数相同时按 ASCII 升序决定。
  3. 构建期如果发现同一个通配模式指向两篇不同内容，会直接报错拒绝发布。
- **导出说明**：构建产物 `meta/redirects.json` 同时记录精确规则与通配规则，由 BloGo 服务端运行时直接处理并热更新；`meta/redirects.conf` 仅包含精确映射供外部参考。

## 站点订阅

BloGo 开箱即用提供三种常见格式的**全文订阅**（同时附带摘要），全部直接返回 **200 OK**（UTF-8）并支持 `GET` / `HEAD`：

| 路由地址 | 格式 | `Content-Type` | 说明 |
| --- | --- | --- | --- |
| `/rss.xml` | RSS 2.0 | `application/rss+xml` | 站点默认发现地址与页脚 RSS 入口 |
| `/feed/` | RSS 2.0 | `application/rss+xml` | 与 `/rss.xml` 内容完全一致，方便兼容常见旧路径 |
| `/feed/rss/` | RSS 1.0 (RDF) | `application/rdf+xml` | 兼容 RDF 订阅客户端 |
| `/feed/atom/` | Atom 1.0 | `application/atom+xml` | 标准 Atom 1.0 全文源 |

订阅生成细节：

- **筛选范围**：只包含 `status: public` 且 `published` 时间不晚于本次构建时间的文章（`pages/`、草稿、Unlisted 与定时未来文章均不进入）。
- **稳定条目标识**：RSS 2.0 的 `guid` 使用内容稳定 `id`；Atom 与 RDF 条目标识使用 `base_url` + 稳定 `id`。调整文章 `slug` 不会让阅读器把旧文章当成新文章重复推送。
- **全文转换**：正文中的相对链接、图片与 `srcset` 会自动按文章地址补全为绝对 URL（保留 `data:` URI），剔除站点主题外壳与统计脚本；包含公式或 Mermaid 的文章在阅读器中会退回为干净可读的源码。
- **日期处理**：文章更新时间取自 `updated`（缺省取 `published`）；当站点暂无公开文章时，Atom 的 feed 级 `updated` 会使用本次构建时间以符合规范。

## Sitemap 与元数据

- `/sitemap.xml` 自动列出全部 `public` 文章、独立页面、分类/标签/归档及列表页（自动排除 `unlisted`、`draft` 与 `/404/`），所有地址均为规范绝对路径。
- `/robots.txt` 自动声明站点 Sitemap 地址。
- 普通模板的公开文章会自动生成 `BlogPosting` JSON-LD 结构化数据，列表页与分类标签页也会自动补全分页标题与 Open Graph 标签，详情请查看 [默认主题与局部导航](theme.md#自动页面元数据)。
