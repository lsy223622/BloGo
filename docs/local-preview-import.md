# 本地博文试用导入

如果你想把现有的 Markdown 笔记或旧博客目录快速导入 BloGo 预览效果，又**不想改动原仓库里的任何文件**，可以使用仓库内置的导入脚本 [scripts/import-preview.py](../scripts/import-preview.py)。

导入产物全部生成在已经被 `.gitignore` 忽略的 `output/` 目录下，不会污染示例内容，也不会影响版本控制。

## 环境要求与快速上手

需要本机已安装 **Python 3.11+** 与 **Git**，然后在仓库根目录执行：

```powershell
python scripts/import-preview.py --source "C:/path/to/Blogs" --older "C:/path/to/older/Blog" --attachments "C:/path/to/pics"
go run ./cmd/blog dev --config output/personal-preview/config.yaml --output site --listen 127.0.0.1:25646
```

### 参数说明

| 参数 | 是否必填 | 默认值 | 说明 |
| --- | --- | --- | --- |
| `--source` | 必填 | — | 主 Markdown 笔记/博客目录（会包含当前工作区未提交的改动，原文件只读） |
| `--older` | 可选 | — | 较旧的一份备份目录，用于与主目录做比对（忽略大小写及文件名中的更新日期差异，不静默覆盖） |
| `--attachments` | 可选 | — | 本地图片/附件候选目录，会在导入报告中盘点路径 |
| `--output` | 可选 | `output/personal-preview` | 试用站点输出目录 |

## 导入规则与生成产物

执行完毕后，`output/personal-preview/` 下会生成可直接启动预览的完整目录：

- 独立的 `content/`（含自动生成的 `site.yaml`）、`static/` 副本与回环预览 `config.yaml`
- `import-map.json`：记录每篇源文件的原始 SHA-256、生成的稳定 ID、输出 URL、日期依据与转换日志
- `IMPORT.md`：可读性更好的汇总核对表格

转换行为说明：

- **发布日期与状态**：仅当正文中明确写明了首次发布日期时标记为 `public`；其余文章若有 Git 首次提交记录则取为近似日期并置为 `draft`，查不到日期则留空（不使用文件 `mtime`）。`友链.md` 导入为无日期独立页面，空 `关于.md` 自动跳过。
- **目录与正文保留**：保留原 `[TOC]` 标记并清理相邻的空目录标题，保留原生 HTML 与外链图片。如果正文引用了缺失的本地资源，后续构建会按 BloGo 正常校验规则报错，方便你逐一核对路径。
- **增量安全重跑**：导入前会校验源目录与 UTF-8 编码，发现错误输入会保留上一次成功生成的试用数据；重复导入只更新映射中的文章和 `static/` 资源副本，不会覆盖你自己额外放进去的目录。

> [!TIP]
> 如果你调整了项目 `templates/` 或 `static/` 下的主题样式，重新执行一次导入命令即可把最新的 `static/` 同步到试用目录（`config.yaml` 中模板直接指向仓库的 `templates/`，`dev` 会实时感应）。

## 脚本单元测试

修改或检查导入逻辑时，可以运行对应的 Python 单元测试：

```sh
python -m unittest discover -s scripts -p 'test_*.py'
```
