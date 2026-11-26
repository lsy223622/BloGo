<div align="center">

<img src="static/images/logo.svg" alt="BloGo Logo" width="76" height="76">

# BloGo

**一个用 Go 写成的极简自托管静态博客 —— 一个程序、一个端口、解压即用。**

[![Release](https://img.shields.io/github/v/release/lsy223622/BloGo?style=flat-square&color=2563eb)](https://github.com/lsy223622/BloGo/releases)
[![Go](https://img.shields.io/badge/Go-1.27.3+-00ADD8?style=flat-square&logo=go&logoColor=white)](go.mod)
[![License](https://img.shields.io/badge/License-GPL--3.0-blue?style=flat-square)](LICENSE)
[![Platform](https://img.shields.io/badge/Platform-Linux%20%7C%20Windows%20Preview-lightgrey?style=flat-square)](https://github.com/lsy223622/BloGo/releases)

[核心特性](#核心特性) · [快速开始](#快速开始) · [Linux 生产部署](#linux-生产部署) · [文档索引](#文档索引) · [从源码开发](#从源码开发)

</div>

---

BloGo 面向喜欢把文章掌握在自己手里的单作者博客：你只需要维护本地的 Markdown / HTML 文件和 YAML 配置，BloGo 会在后台把整站预生成为纯静态 HTML，并在**同一个进程、同一个端口**里同时提供静态页面服务、轻量访问统计和定时构建刷新。

下载发行包、解压、改几行配置就能直接上线，服务器不需要安装 Go、Node.js、Python 或任何独立数据库服务。

## 核心特性

- **零运行依赖，单进程托管**：Linux 发行包只包含静态编译的二进制文件与默认资源，内置 HTTP 服务、定时扫描重建、统计采集和定时报告生成；前面只需挂一层反向代理处理域名与 HTTPS。
- **预生成 HTML 与原子发布**：所有页面在构建阶段完成渲染，访客请求直接读取静态产物，不执行 Markdown 解析、模板渲染或 SQL 查询；Linux 下支持 `staging -> releases -> current` 同文件系统原子切换，构建失败时自动保留上一版正常页面。
- **清爽的三栏阅读主题**：参考 Jasmine 2.5.5 布局风格，提供自适应亮/暗/跟随系统三态切换、原生 `<dialog>` 图片灯箱、代码高亮与一键复制/自动换行，并结合自托管 Swup 实现无刷新局部导航；即使完全禁用 JavaScript，正文、导航与公式源码依然完整可读。
- **开箱即用的写作能力**：支持 GFM、脚注、`[TOC]` 目录、自托管 KaTeX 数学公式与 Mermaid 图表（仅在包含对应内容的页面按需加载），支持文章/独立页面/完整 HTML (`standalone`) 与自动摘要提取。
- **隐私优先的内置统计**：使用内置 SQLite (WAL) 存储每日汇总与可选明细，每日 UV 通过随机访客 ID + 本地密钥做 HMAC-SHA256 去重，不依赖第三方追踪脚本；提供公开阅读量 JSON 和仅本地可查的离线 HTML 报告。
- **对迁移与订阅友好**：原生支持精确别名与单段通配符 `*` 301 重定向，自动生成 Sitemap、BlogPosting JSON-LD，以及 RSS 2.0、RSS 1.0 (RDF)、Atom 1.0 全文订阅源。

## 目录结构

解压发行包后，站点目录结构一目了然：

```text
BloGo/
├── blog                  # 主程序（Windows 预览包为 blog.exe）
├── config.yaml           # 后台运行配置（监听地址、域名、扫描周期、统计开关）
├── content/              # 你的个人内容目录（升级时务必保留）
│   ├── site.yaml         # 站点展示配置（名称、简介、头像、分类与标签）
│   ├── posts/            # 博客文章（Markdown）
│   ├── pages/            # 独立页面（如 about.md、links.md 或 .html 页面）
│   └── assets/           # 图片与附件（/media/foo 对应 content/assets/foo）
├── templates/            # 默认页面模板
├── static/               # 默认样式、脚本、字体与自托管前端库
├── deploy/               # systemd 服务文件与 Nginx 反代示例
├── docs/                 # 使用与运维文档
└── data/                 # 首次运行后自动生成（发布快照、SQLite 数据库、私有报告）
```

## 快速开始

### 1. Linux 快速试运行

前往 [Releases](https://github.com/lsy223622/BloGo/releases) 下载对应架构的正式包（`linux-amd64` 或 `linux-arm64`），核对 `SHA256SUMS` 后解压：

```sh
tar -xzf BloGo-vX.Y.Z-linux-amd64.tar.gz
cd BloGo-vX.Y.Z-linux-amd64
```

先按你的需求修改 `config.yaml` 和 `content/site.yaml`（如果只是本机试用，默认配置已经可以跑起来），然后启动：

```sh
./blog serve
```

打开浏览器访问 <http://127.0.0.1:25646/> 即可看到示例站点。首次启动会自动创建私有的 `data/` 目录，默认每 60 秒扫描一次内容变更、每 5 分钟刷新一次统计报告。

### 2. Windows 本地写作预览

如果你在 Windows 上写文章、调样式，可以下载 `-preview.zip` 包，解压后在目录内运行：

```powershell
.\blog.exe dev
```

`dev` 模式默认监听 `127.0.0.1:25646`，会包含 `status: draft` 的草稿文章，检测到文件修改后自动重建并刷新浏览器。预览模式的统计和快照都隔离存放在 `data/dev/` 下，不会污染正式数据，且草稿页不会触发统计采集。

### 3. 写你的第一篇文章

在 `content/posts/` 下新建一个 Markdown 文件（例如 `hello-world.md`）：

```markdown
---
id: hello-world
title: 你好，BloGo
status: public
published: "2026-10-24T09:00:00+08:00"
categories:
  - tech
tags:
  - esp32
---

这是我的第一篇博客正文。如果需要插入本地图片，把文件放进 `content/assets/photo.png`，然后在正文里写：

![示例图片](/media/photo.png)
```

> [!TIP]
> `id` 和 `slug` 缺省时会自动从文件名推导；如果文件名包含中文，建议手动指定全小写 ASCII 的 `id` / `slug`（或自定义 `permalink`），以保持链接和历史统计身份稳定。

## Linux 生产部署

试运行确认没问题后，按 `Ctrl+C` 停止 `./blog serve`。保持终端停留在解压目录（能看到 `blog`、`config.yaml` 和 `content/`），使用有 `sudo` 权限的账号执行以下安装步骤，即可将站点部署到 `/opt/blogo` 并交由专用无登录账号 `blogo` 与 `systemd` 托管：

```sh
sudo useradd --system --user-group --home /opt/blogo --shell /usr/sbin/nologin blogo
sudo install -d -m 0755 /opt/blogo
sudo cp -a . /opt/blogo/
sudo install -d -o blogo -g blogo -m 0700 /opt/blogo/data
sudo chown -R blogo:blogo /opt/blogo/data
sudo install -m 0644 /opt/blogo/deploy/blogo.service /etc/systemd/system/blogo.service
sudo systemctl daemon-reload
sudo systemctl enable --now blogo
sudo journalctl -u blogo -f
```

出现正常启动日志后按 `Ctrl+C` 退出日志查看，服务会在后台继续运行。

接下来完成上线前的两件事：

1. 在 `/opt/blogo/config.yaml` 中把 `server.base_url` 改为你的正式域名（例如 `https://blog.example.com`），修改后执行 `sudo systemctl restart blogo`。
2. 配置 Nginx / OpenResty / Caddy 等反向代理并启用 HTTPS，将所有请求转发到 `127.0.0.1:25646`（可直接参考 [deploy/nginx.conf.example](deploy/nginx.conf.example)）。如果反代位于另一台机器，记得在 `server.trusted_proxies` 中填写代理服务器 IP 或 CIDR。

> [!IMPORTANT]
> 离线统计报告默认生成在 `data/private/report.html`（预览模式在 `data/dev/private/report.html`），出于隐私保护它**不通过 HTTP 暴露**，需要查看时直接通过 SSH/SCP 取回本地用浏览器打开即可。完整运维、备份与原位升级流程请阅读 [Linux 部署、备份与升级](docs/deployment.md)。

## 文档索引

| 文档 | 内容说明 |
| --- | --- |
| [配置与命令](docs/configuration.md) | `config.yaml` 与 `content/site.yaml` 全部字段、热更新范围及 7 个 CLI 子命令用法 |
| [内容结构、路由与订阅](docs/content-output.md) | 文章/页面身份、三种可见性、分类标签规则、通配符别名、RSS/RDF/Atom 全文订阅 |
| [文章格式与 Markdown 完整示例](docs/content-example.md) | 可直接复制试用的标准文章模板，涵盖全部 14 个 Front Matter 字段与 Markdown 语法 |
| [Markdown 渲染特性](docs/markdown-support.md) | Goldmark 扩展、`[TOC]` 目录、Chroma 代码高亮、KaTeX 公式、Mermaid 图表与摘要规则 |
| [默认主题与局部导航](docs/theme.md) | 三栏布局、Logo/Favicon/友链/站长名片定制、暗色模式、图片灯箱、Swup 与 SEO 元数据 |
| [构建、快照与原子发布](docs/build.md) | 内容指纹、快照校验、失败保留策略、Linux 原子切换与 Windows 预览目录机制 |
| [Linux 部署、备份与升级](docs/deployment.md) | 首次安装、systemd 权限边界、反代设置、数据库与密钥配套备份、原位升级与回滚 |
| [统计与隐私说明](docs/statistics.md) | 零 Cookie 访客去重、`/api/events` 协议、限流与可信代理、可选详细模式与离线报告 |
| [本地博文试用导入](docs/local-preview-import.md) | 使用 `scripts/import-preview.py` 在不修改原仓库的情况下导入本地 Markdown 笔记预览 |
| [安全与发行验收](docs/security-validation.md) | 本地测试套件、Docker 隔离集成测试、发行包校验与安全边界说明 |

如果你关心内部模块划分与历史架构演进，还可以查阅 [技术设计](docs/design/DESIGN.md)、[工程实施索引](docs/design/IMPLEMENTATION_PLAN.md) 与 [发行简化方案](docs/design/RELEASE_SIMPLIFICATION.md)。

## 从源码开发

从源码编译或运行全套测试需要 **Go 1.27.3+**（与 `go.mod` 中声明的最低安全版本一致）；前端和工具脚本测试另需 Node.js 与 Python 3.11+（这些均**不是**发行包的运行依赖）：

```sh
go test ./...
go vet ./...
node --test scripts/*browser.test.cjs
python -m unittest discover -s scripts -p 'test_*.py'
go run ./cmd/blog dev
```

GitHub Actions 会在打 `v*` 标签时自动执行测试、锁定依赖构建三平台二进制文件、通过白名单收集运行时资源与依赖许可证、校验归档并发布 Release 与 `SHA256SUMS`。

## 致谢与许可

- 默认主题布局灵感来自 Kent Liao 的 [Jasmine](https://github.com/liaocp666/Jasmine)（GPLv3）。
- 前端渐进增强与图标基于自托管开源项目：[Swup](https://swup.js.org/)、[KaTeX](https://katex.org/)、[Mermaid](https://mermaid.js.org/) 与 [Tabler Icons](https://tabler.io/icons)。
- 本项目基于 [GNU General Public License v3.0](LICENSE) 开源。
