# 配置与命令

BloGo 把配置明确分成两份：

- **`config.yaml`**：管后台运行（监听地址、正式域名、可信反代、时区、目录路径、构建与统计参数）。
- **`content/site.yaml`**：管对外展示（站点名称、副标题、语言、分页条数、Logo/Favicon、站长名片、分类与标签）。

这样拆开后，日常写作或换服务器部署互不干扰；程序更新默认模板和静态资源时，也不会覆写你的个性化配置。

> [!IMPORTANT]
> 两份配置都使用**严格 YAML** 解析：出现拼写错误的未知键、重复键、字段类型错误或非法时间格式时，程序会直接拒绝加载并给出具体报错位置。如果是在运行中改坏了配置，BloGo 会继续沿用上一次有效配置并在日志里报错，不会让站点突然挂掉。

## 运行配置（`config.yaml`）

所有相对路径（包括 `paths.*` 和 `blog build --output`）都**以 `config.yaml` 所在目录为基准**，与你在哪个目录执行命令无关。

```yaml
server:
  listen_addr: 127.0.0.1:25646
  base_url: http://127.0.0.1:25646
  trusted_proxies:
    - 127.0.0.1
    - "::1"

timezone: Asia/Shanghai

paths:
  content: content
  templates: templates
  static: static
  data: data

build:
  scan_interval: 60s
  keep_releases: 3
  strict_links: false

stats:
  enabled: true
  report_interval: 5m
  event_retention: 72h
  visitor_retention: 168h
  details:
    enabled: false
    retention: 168h
```

### 字段说明与热更新范围

| 配置项 | 默认值 | 说明 | 修改后生效方式 |
| --- | --- | --- | --- |
| `server.listen_addr` | `127.0.0.1:25646` | HTTP 监听地址，仅接受回环 IP + 端口 | 需重启 |
| `server.base_url` | `http://127.0.0.1:25646` | 对外公开访问的站点 origin（如 `https://blog.example.com`），不要带子路径、尾斜杠参数或 `#` | 需重启 |
| `server.trusted_proxies` | `["127.0.0.1", "::1"]` | 可信反向代理 IP 或 CIDR；跨机部署反代时填写代理节点的真实 IP/网段 | 热更新 |
| `timezone` | `Asia/Shanghai` | 标准 IANA 时区名称（程序内置 tzdata，不依赖系统时区库） | 需重启 |
| `paths.content` | `content` | 文章、独立页面、附件与 `site.yaml` 的根目录 | 需重启 |
| `paths.templates` | `templates` | 页面模板目录 | 需重启 |
| `paths.static` | `static` | 默认静态资源目录（映射站点根路径） | 需重启 |
| `paths.data` | `data` | 运行期私有数据目录（发布快照、数据库、报告），**禁止与输入目录重叠** | 需重启 |
| `build.scan_interval` | `60s` | 内容变更扫描周期；改短该值也会很快被独立配置检查识别到 | 热更新 |
| `build.keep_releases` | `3` | `releases/` 目录保留的历史网页构建份数（始终包含当前在线版本） | 热更新 |
| `build.strict_links` | `false` | 设为 `true` 时，正文中存在失效的站内内容链接会导致构建失败；本地资源缺失无论开关都会失败 | 热更新 |
| `stats.enabled` | `true` | 是否开启访问事件采集与统计报告 | 热更新 |
| `stats.report_interval` | `5m` | 公开 `/data/stats.json` 与离线 `report.html` 的刷新间隔 | 热更新 |
| `stats.event_retention` | `72h` | 浏览事件幂等去重记录的保留时长 | 热更新 |
| `stats.visitor_retention` | `168h` | 每日访客摘要的保留时长 | 热更新 |
| `stats.details.enabled` | `false` | 是否记录逐次访问明细（IP、UA、语言等） | 热更新 |
| `stats.details.retention` | `168h` | 详细访问流水保留时长；缩短后会在下次清理时生效 | 热更新 |

> [!NOTE]
> 修改需要重启的字段后，运行中的 `serve` 会跳过这轮变更并在日志里输出 `restart required`，同时保持原服务继续在线。执行 `sudo systemctl restart blogo` 后即可生效。

## 展示配置（`content/site.yaml`）

`content/site.yaml` 和文章一样参与构建指纹校验——改完保存后，下一轮扫描会自动重建页面，不需要重启服务。

```yaml
schema_version: 1
title: BloGo
subtitle: 记录，思考，分享。
language: zh-CN
page_size: 10
summary_max_chars: 160
logo: /images/logo.svg
favicon: /images/favicon.svg

profile:
  - type: github
    label: GitHub
    url: https://github.com/example
  - type: email
    label: hello@example.com

categories:
  tech:
    name: 技术 / Tech
    description: 工程实践与折腾记录
  hardware:
    name: 硬件 & PCB
    parent: tech

tags:
  esp32:
    name: ESP32
```

### 字段说明

| 字段 | 默认值 | 说明 |
| --- | --- | --- |
| `schema_version` | 必填 `1` | 站点配置格式版本，当前固定为 `1` |
| `title` | 必填 | 站点主标题 |
| `subtitle` | `""` | 站点副标题，同时作为首页默认描述 |
| `language` | `zh-CN` | `<html lang="...">` 属性值 |
| `page_size` | `10` | 文章列表每页显示篇数（正整数） |
| `summary_max_chars` | `160` | 自动摘要最大 Unicode 字符数（正整数） |
| `logo` | `/images/logo.svg` | 导航栏左上角 Logo 的站内绝对路径（使用透明 SVG 遮罩，颜色跟随主题强调色） |
| `favicon` | `/images/favicon.svg` | 站点图标的站内绝对路径 |
| `profile` | `[]` | 右侧栏“关于站长”条目；`type` 支持 `qq`、`email`、`github`、`website`、`cc`（`email` 会自动混淆，仅填 `label` 即可） |
| `categories` | `{}` | 分类字典；键为小写 ASCII ID，支持 `name`、`parent`、`description`、`extra` |
| `tags` | `{}` | 标签字典；键为小写 ASCII ID，支持 `name`、`description`、`extra` |

> [!TIP]
> 把你自己的图片、Logo 或附件放到 `content/assets/` 下，例如 `content/assets/brand/logo.svg`，在配置和文章里用 `/media/brand/logo.svg` 引用即可。附件也会纳入一致构建快照，缺失文件会立即在构建期报错，不会等到线上 404 才发现。

## 命令行工具（`blog`）

程序提供 7 个子命令，所有子命令都支持 `--config <路径>`（默认当前目录的 `config.yaml`）和 `--help`。执行失败时会返回非零退出码。

| 命令 | 典型用法 | 适用场景与说明 |
| --- | --- | --- |
| `serve` | `./blog serve` | **Linux 生产入口**。单进程包揽构建、静态站点服务、统计接口、定时报告和旧版本清理 |
| `dev` | `blog dev --listen 127.0.0.1:25646` | **本地预览入口**（Windows/Linux 通用）。包含 `draft` 草稿并自动刷新浏览器，快照与统计隔离保存在 `data/dev/`（可选 `--output` 指定预览快照目录，默认 `data/dev/previews`） |
| `build` | `blog build --output output/site` | **独立生产构建**。生成干净的 `public/` 与 `meta/` 目录，适合手动检查或自定义交付 |
| `publish` | `./blog publish` | 手工触发一次生产构建并原子切换 Linux `data/current` |
| `watch` | `./blog watch` | 仅运行后台内容扫描和原子发布循环，不启动 HTTP 服务 |
| `stats` | `./blog stats` | 仅启动统计采集服务（使用当前正式 Manifest 与 `data/statistics/stats.db`），用于调试 |
| `report` | `./blog report` | 立即生成一次公开 `stats.json` 与离线 `private/report.html` |

> [!WARNING]
> 日常生产环境只运行 `blog serve` 即可。请勿在 `blog serve` 运行期间同时对同一份 `data/` 目录执行 `publish`、`watch`、`stats` 或 `report`，以免争用锁、端口或数据文件。
