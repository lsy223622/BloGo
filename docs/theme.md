# 默认主题与局部导航

BloGo 默认主题的设计参考了 [Jasmine 2.5.5](https://github.com/liaocp666/Jasmine)（Kent Liao，GPLv3）的三栏阅读布局，并由本仓库用 Go HTML 模板与原生 CSS/JS 从零实现（未复用其 PHP、字体或打包样式）。

核心原则是**内容优先、渐进增强**：

- **桌面端**采用 `1 / 8 / 3` 的三栏结构：左侧固定导航栏、中间独立滚动阅读区、右侧信息栏。
- **移动端**自动收起为单列，顶部展示导航与站点标题，正文与右侧信息栏自然顺序排列；当窗口高度不超过 `440px`（如横屏手机）时自动切为整页滚动，把尽可能多的视野留给文章。
- **零 JS 可用**：即使访客完全关闭 JavaScript，所有页面正文、目录、导航链接、代码高亮与公式源码依然完整可读。

## 站点视觉与栏目定制

大部分品牌与栏目展示都可以直接在 `content/site.yaml` 与文章 Front Matter 中完成，无需改动模板文件。

### Logo 与 Favicon

- **`logo`**：默认 `/images/logo.svg`。模板将其作为 CSS `mask-image` 遮罩渲染，保持原图比例并自动跟随当前主题强调色。
- **`favicon`**：默认 `/images/favicon.svg`，直接作为站点图标输出。
- 你自己的图标文件请放进 `content/assets/`（例如 `content/assets/brand/logo.svg`），在 `content/site.yaml` 中填写 `/media/brand/logo.svg` 即可。

### 分类与独立页面导航

- 左侧导航在“首页”与“标签”之间直接列出所有**存在 `public` 文章**的已配置分类。
- “关于”与“友链”入口仅在对应独立页面设为 `status: public` 时自动出现。
- 首页与 `/updates/` 页面会自动隐藏右侧栏里重复的“最近更新”模块；`/tags/` 索引页会自动隐藏右侧栏的重复标签云。

### 站长名片（`profile`）

在 `content/site.yaml` 中配置 `profile` 后，右侧栏标签下方会按列表顺序展示“关于站长”：

```yaml
profile:
  - type: github
    label: GitHub
    url: https://github.com/example
  - type: email
    label: hello@example.com
  - type: cc
    label: CC BY-NC-SA 4.0
    url: https://creativecommons.org/licenses/by-nc-sa/4.0/
```

- 支持的 `type`：`qq`、`email`、`github`、`website`、`cc`（图标内置于 `static/images/profile.svg`，跟随正文颜色）。
- `url` 可省略；省略时显示为纯文字。
- `email` 类型只需填写 `label` 邮箱地址：构建时会自动进行编码混淆（不生成 `mailto:`），页面加载后由本地 JS 还原为可选中复制的普通文字，用来防备简单的正则抓取脚本。

### 文章封面与友链卡片

- **文章封面（`extra.cover`）**：在文章 Front Matter 中设置 `extra.cover: /media/cover.jpg`，文章列表条目右侧会显示缩略封面图。
- **友链卡片（`extra.links`）**：通常写在 `content/pages/links.md` 的 Front Matter 中，主题会按列表顺序渲染两列卡片：

```yaml
extra:
  links:
    - name: 朋友的博客
      url: https://example.com/
      image: /images/avatar-default.svg
      description: 一句话介绍这个网站。
```

如果外部头像图加载失败，前端会自动回退到内置默认头像 `/images/avatar-default.svg`。

## 交互与浏览体验

- **三态主题切换**：支持 `系统 -> 浅色 -> 深色` 循环切换并保存到 `localStorage`（存储受限时依然可临时切换）。系统模式下会实时响应操作系统的浅/深色切换；代码块、Mermaid 图表与系统图标也会同步切换。
- **原生灯箱预览**：正文中未包裹在超链接里的图片，点击后通过原生 `<dialog>` 弹出居中大图预览（带约 240ms 的平滑缩放与遮罩过渡），点击遮罩、关闭按钮或按 `Escape` 可退出并把焦点还回原图。
- **代码块工具栏**：所有非 Mermaid 代码块右上角均提供自动换行切换与一键复制按钮，支持鼠标悬停、键盘焦点及触屏短时提示（约 1.2 秒后自动淡出）。
- **宽表格兼容**：正文表格保留合理的最小列宽，在手机窄屏下支持表格容器内部横向滚动，长链接自动断行。

## Swup 无刷新局部导航

站内切换使用自托管的 Swup 4.10.0 与 Scroll Plugin 4.0.0，默认只替换 `#main` 阅读区，保持左侧导航、站点标题栏与右侧信息栏稳定不动，并由 `BloGoPage.init/destroy` 统一接管局部资源初始化与清理。

出现以下任意情况时，会自动退回为常规的浏览器整页跳转，保证功能绝对可靠：

- 目标页面正文包含作者自定义的 `<script>` 标签，或属于独立完整 HTML（`layout: standalone`）。
- 新旧页面的运行时静态资源（`theme.css` / `theme.js` / `navigation.js` 等构建哈希）版本不一致（例如网站刚发布新版本）。
- 点击了带 `data-no-swup` 的链接、外链、图片/PDF 等非 HTML 附件，或者网络/脚本发生异常。

每次通过 Swup 切换页面时，除了更新正文外，还会自动同步：

- 页面 `<title>`、`description`、`canonical`、`robots`、Open Graph 标签和结构化数据；
- 导航栏 `aria-current="location"` 状态与历史滚动位置（桌面/移动端/短屏分别记忆）；
- 统计身份与防重放标记（使用来源页面的主机名作为内部来路，避免迟到的旧脚本错误记入新页面）。

> [!NOTE]
> 所有第三方前端依赖（Swup、KaTeX 0.19.0、Mermaid 12.2.0、Tabler Icons）均自托管在 `static/vendor/` 目录并附带完整开源许可证，**运行时没有任何外部 CDN 请求**。

## 自动页面元数据

BloGo 会直接根据 `content/site.yaml` 与每篇内容自身的元数据自动生成 SEO 与社交分享信息，不需要作者逐篇重复配置：

- **标题与描述**：首页使用 `site.yaml` 的 `title` 与 `subtitle`；文章页复用文章 `title` 与 `summary`；分类/标签页带入栏目上下文与配置的 `description`。
- **分页页码标识**：列表总页数大于 1 时（从第 1 页起），列表标题旁会显示“第 N / M 页”，`<title>`、`og:title` 同步包含页码，`canonical` 指向当前分页 URL。
- **JSON-LD 结构化数据**：普通模板的 `public` 文章会在 `<head>` 输出安全编码后的 `BlogPosting` JSON-LD（包含标题、规范 URL、发布时间；仅在显式提供 `updated` 时输出 `dateModified`，仅在设置 `extra.cover` 时输出绝对图片地址，不编造作者或拿 Logo 充当配图）。Swup 切回列表页时会自动移除上一篇文章的结构化数据节点。

## 模板、静态资源与自定义

- **`templates/`**：目录下的 `.html` / `.tmpl` 文件定义 `page` 模板。所有元数据都经过 Go `html/template` 上下文自动转义；只有渲染后的 Markdown 正文或作者 HTML 会填入可信 HTML 槽位。模板外壳会在启动构建前预先压缩结构，再填入正文，因此作者正文中穿插的内联脚本与样式不会被误改写。
- **`static/`**：映射站点根路径（例如 `static/images/go.svg` 对应 `/images/go.svg`）。构建时会自动压缩受管的 `theme.css`、`theme.js`、`navigation.js`、`stats.js` 以及生成的 `highlight.css`，并生成带 16 位内容哈希的文件名（如 `/assets/theme.<hash>.css`），服务端会自动下发 `Cache-Control: public, max-age=31536000, immutable`。
- **允许的静态文件类型**：支持常见网页与媒体格式（`.css`、`.js`、`.json`、`.xml`、`.txt`、`.svg`、`.png`、`.jpg`、`.jpeg`、`.webp`、`.gif`、`.avif`、`.ico`、`.woff`、`.woff2`、`.ttf`、`.otf`、`.pdf`、`.webm`、`.mp4`、`.mp3`、`.ogg`）以及无扩展名的 `LICENSE` 文件。符号链接、特殊文件以及静态 `.html` 均禁止放入静态资源目录（HTML 页面请统一放在 `content/pages/`）。
