---
id: article-format-example
title: BloGo 文章格式与 Markdown 语法示例
slug: article-format-example
status: draft
published: "2026-10-24T09:00:00+08:00"
updated: "2026-10-24T10:00:00+08:00"
layout: article
permalink: /posts/article-format-example/
aliases:
  - /old-article-format/
  - /legacy-format.html
  - /legacy-format/replies-*
categories:
  - tech
tags:
  - esp32
summary: >-
  一篇可直接复制使用的完整文章源文件示例，覆盖 BloGo 全部 14 个 Front Matter 字段、
  默认主题扩展（封面与友链）以及 Markdown、目录、代码、公式和 Mermaid 图表语法。
stats: false
extra:
  cover: /images/example.svg
  links:
    - name: Go 语言官网
      url: https://go.dev/
      image: /images/avatar-default.svg
      description: 友链卡片示例，写普通文章时可直接删掉整个 links 字段。
---

[TOC]

# 如何使用这份示例

这份文档**本身就是一篇合法的 BloGo 文章源文件**。把它复制到 `content/posts/article-format-example.md`，启动本地预览就能直接看到渲染效果（当前 `status` 为 `draft`，正式构建不会发布它）。

文件顶部两个 `---` 之间是 YAML Front Matter，后面紧跟 Markdown 正文。写作时请注意：

- 使用 UTF-8 编码、空格缩进（不要用 Tab 缩进 YAML）。
- 如果字符串里包含 `: `、`#` 等特殊字符，用引号包起来（例如 `"标题：副标题"`）。
- 需要把多行摘要折成一段话时用 `>-`；需要保留原始换行时用 `|`。

日常写文章通常不需要写全 14 个字段，下面这个精简模板就够用了：

```markdown
---
id: my-first-post
title: 我的第一篇文章
status: draft
published: "2026-10-24T09:00:00+08:00"
categories:
  - tech
tags:
  - esp32
---

从这里开始写正文……
```

> [!TIP]
> 默认文章放在 `content/posts/`，独立页面放在 `content/pages/`，图片和附件放在 `content/assets/`（例如 `content/assets/photo.png` 在正文里写为 `/media/photo.png`）。

## 全部 Front Matter 字段说明

以下是 BloGo 支持的全部 14 个顶层字段。用不到的可选字段直接省略即可，不必留空字符串或空列表；如果出现未定义的顶层字段会报错，自定义数据请放在 `extra` 下。

| 字段 | 必填与默认值 | 说明 |
| --- | --- | --- |
| `id` | 默认同 `slug` | 稳定内容身份，仅允许小写 ASCII 字母、数字和单个连字符（如 `my-first-post`）。修改文章路径后保持 `id` 不变，就能延续统计计数和订阅 GUID |
| `title` | `public`/`unlisted` 必填 | 页面标题，建议草稿也填写 |
| `slug` | 默认从文件名生成 | URL 名称段，规则同 `id`。省略时自动转小写并把空格/下划线替换为 `-`；**中文文件名必须显式指定 ASCII `slug`** |
| `status` | 默认 `draft` | 可选 `draft`（仅 `dev` 可见）、`unlisted`（直链可访但带 `noindex` 且不上列表）、`public`（公开发布） |
| `published` | 公开/不列出文章必填 | 支持 `2026-10-24` 或完整 RFC 3339 时间（如 `"2026-10-24T09:00:00+08:00"`）；不写时区时按 `config.yaml` 的站点时区解析 |
| `updated` | 缺省同 `published` | 更新日期，不能早于 `published`。决定 `/updates/` 排序及 Sitemap 更新时间 |
| `layout` | 文章默认 `article` | 文章 `.md` 只用 `article`；独立页面 `.md` 默认 `page`（可选 `article`）；独立页面 `.html` 默认 `standalone`（可选 `page`） |
| `permalink` | 默认 `/posts/{slug}/` | 自定义站内规范路径（如 `/notes/my-post/`）。独立页面默认为 `/{slug}/`（保留 `pages/` 下的子目录） |
| `aliases` | `[]` | 旧地址 301 重定向列表，只写站内路径（支持单段通配符 `*`），不要填域名、查询参数或 `#` |
| `categories` | `[]` | 分类 ID 列表，需对应 `content/site.yaml` 中的 `categories`；只写未配置分类时文章仍会正常生成，视为无分类 |
| `tags` | `[]` | 标签 ID 列表，需对应 `content/site.yaml` 中的 `tags` |
| `summary` | 默认自动提取 | 手写摘要优先；留空时自动提取正文第一段纯文字并按 `summary_max_chars` 截断（HTML 页面默认为空） |
| `stats` | 默认 `true` | 是否允许对该页面采集阅读量统计 |
| `extra` | `{}` | 扩展字段映射；默认主题会读取 `extra.cover`（文章封面）和 `extra.links`（友链卡片） |

### 封面图与友链扩展

给文章列表增加缩略封面图，在 `extra.cover` 填写本地路径即可：

```yaml
extra:
  cover: /images/example.svg
```

友链通常配置在独立页面 `content/pages/links.md` 的 `extra.links` 下，主题会按顺序渲染卡片：

```yaml
extra:
  links:
    - name: 朋友的博客
      url: https://example.com/
      image: /images/avatar-default.svg
      description: 一句话介绍这个站点。
```

四个字段分别为名称、链接、头像和介绍；当头像加载失败时，浏览器会自动回退到本地默认头像。

### 独立页面与原生 HTML 页面

放在 `content/pages/` 下的文件会被识别为独立页面，不要求填写 `published`：

```yaml
---
id: about
title: 关于
slug: about
status: public
layout: page
permalink: /about/
stats: false
---

这里写关于页面的 Markdown 内容。
```

如果把 `.html` 文件放进 `content/pages/`：

- 设置 `layout: page`：把你的 HTML 片段嵌入默认主题的三栏布局中。
- 设置 `layout: standalone`：保留完整的独立 HTML 文档（正文需自带 `<!doctype html>`、`<html>`、`<head>`、`<body>`）。如果设为 `status: unlisted`，请在 `<head>` 中自行加上 `<meta name="robots" content="noindex">`。

---

# Markdown 语法效果演示

## 段落、换行与文字格式

空行用于分隔段落。需要在段内强制换行时，可以在行末加两个空格或一个反斜杠：

第一行结尾带一个反斜杠。\
第二行会从新的一行开始。

支持 **加粗**、*斜体*、***粗斜体***、~~删除线~~ 和 `行内代码`（例如版本号 `v4.3.0-beta`，在自动摘要中也会保留文字）。

反斜杠可以转义特殊符号：\*这不是斜体\*，\[这不是链接\]。也可以写 HTML 实体：`&amp;` 显示为 &amp;，`&lt;` 显示为 &lt;。

## 标题与目录

支持 `#` 到 `######` 六级标题，程序会自动生成稳定且去重的锚点 ID。

只要在正文中另起一个空行隔开的独立段落写上 `[TOC]`（大小写均可，如本文开头），BloGo 就会在那里插入文章目录；代码块、引用块或原生 HTML 里的 `[TOC]` 不会被误触发。

## 链接与图片

普通链接写法：[Go 官方网站](https://go.dev/)。

引用式链接写法：[Go 网站][go-site]，完整 URL 也可直接写成 <https://go.dev/>。

[go-site]: https://go.dev/ "Go 官方网站"

图片使用 `![替代文字](图片地址)`，支持本地路径（`/media/...` 或 `/images/...`）与外链：

![本地图片示例](/images/go.svg)

> [!NOTE]
> 没有被包裹在超链接里的正文图片，点击后会自动触发居中缩放灯箱预览，按 `Escape` 或点击遮罩即可关闭。

## 列表与任务列表

- 无序列表第一项
- 无序列表第二项
  - 缩进的子列表项
  - 同级子列表项

1. 有序列表第一项
2. 有序列表第二项

- [x] 已完成的任务
- [ ] 待处理的任务

## 引用与分隔线

> 这是一段引用内容。
>
> 支持分成多个段落，
>
> > 也支持嵌套引用。

下方是水平分隔线：

---

## 表格

```markdown
| 左对齐 | 居中 | 右对齐 |
| :--- | :---: | ---: |
| 技术文章 | Go | 12 |
```

渲染效果如下（窄屏下表格区域支持横向滚动，不会把文字挤成竖排）：

| 左对齐 | 居中 | 右对齐 |
| :--- | :---: | ---: |
| 技术文章 | Go | 12 |
| 生活随笔 | Markdown | 3 |

## 代码块

围栏代码块后写上语言名称即可在构建时完成语法高亮，右上角附带自动换行切换和一键复制按钮：

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, BloGo!")
}
```

未指定或未识别的语言会按纯文本展示：

```text
这是一段纯文本示例，点击右上角即可复制整段源码。
```

如果需要展示包含三反引号的 Markdown 片段，外层使用四个反引号即可：

````markdown
```go
fmt.Println("内层代码块")
```
````

## 数学公式

行内公式用单个 `$` 包裹，例如 $E = mc^2$ 和 $a^2 + b^2 = c^2$。块级公式用独占一行的 `$$` 包裹：

$$
\sum_{i=1}^{n} i = \frac{n(n+1)}{2}
$$

公式会在浏览器中由自托管 KaTeX 按需渲染；代码块或行内代码中的 `$` 不会被当成公式，禁用 JS 时仍可直接阅读原始 TeX 公式。

## Mermaid 图表

将代码围栏语言设为 `mermaid`，即可绘制流程图、时序图等图表，并跟随网站深浅色自动切换主题：

```mermaid
flowchart LR
    A[编写 Markdown] --> B[Go 构建静态 HTML]
    B --> C[浏览器无刷新阅读]
```

## 脚注

正文里可以插入脚注引用[^example]，脚注内容统一写在文末（位置任意）。

[^example]: 这是一条脚注内容示例，点击末尾的返回箭头可以跳回正文引用处。

## 原生 HTML

Markdown 正文里可以直接嵌入作者自己编写的原生 HTML 标签（例如折叠面板），它们会按作者可信内容原样保留：

<details>
<summary>点击展开补充说明</summary>
<p>这里是原生 HTML 折叠块里的内容。</p>
</details>
