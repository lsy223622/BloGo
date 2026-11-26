# 安全与发行验收

本文面向贡献者与维护者，梳理 BloGo 的安全边界、本地验证命令以及发布包的验收检查清单。

## 核心安全设计边界

- **HTTP 暴露面最小化**：服务端只提供当前成功构建的 `public/` 静态产物、`/api/events`（POST）与 `/data/stats.json`（GET/HEAD）。`config.yaml`、`content/` 源文件、`meta/`、SQLite 数据库、`visitor.key` 与 `private/report.html` 均无法通过 HTTP 读取；路径穿越、符号链接与目录遍历一律拒绝。
- **隐私数据不出端**：开启统计时，公开 JSON 中不包含访客 IP、User-Agent、语言、访客摘要或 Unlisted 页面记录；关闭 `stats.enabled` 时两个统计端点直接返回 404，前端也不再注入统计脚本。
- **工具链最低安全基线**：[ci.yml](../.github/workflows/ci.yml) 与 [release.yml](../.github/workflows/release.yml) 均直接从 [go.mod](../go.mod) 的 `go` 指令读取版本并强制设置 `GOTOOLCHAIN=local`，确保安全补丁版之前的旧工具链无法意外编出正式包。

> [!IMPORTANT]
> Go 标准库安全漏洞只有用升级后的工具链**重新编译二进制并重新打包**才会生效；单纯修改 workflow 文件不会修复已发布的归档。发布新补丁包时应使用新的语义版本号与新的 `SHA256SUMS`，保留历史版本供维护者对照升级。

## 本地自动化测试

在仓库根目录执行以下验证命令：

```sh
# 1. Go 静态检查与全部单元/集成测试
go vet ./...
go test ./...

# 2. 前端交互、主题、Swup 与统计脚本测试
node --test scripts/*browser.test.cjs

# 3. 导入与打包脚本测试
python -m unittest discover -s scripts -p 'test_*.py'
```

### Linux 容器隔离集成测试

在 Windows 上开发时，涉及 Linux 权限模型、文件锁（`run.lock`）与原子符号链接发布的集成测试，可通过 [scripts/verify-stack.ps1](../scripts/verify-stack.ps1) 在隔离、无网络、只读根文件系统的 Linux 容器内执行。容器内以单个普通 UID 运行，专门用于核对反代透传 IP、301/404、缓存头、私有路径拒绝、构建失败保留、进程重启去重及数据库/密钥恢复（不接触任何生产环境）。

## 发行包解包验收清单

正式验收**不能只看源码测试结果**，必须把打出来的归档包解压缩到**没有安装 Go、Node.js 和 Python** 的干净环境中逐项核对：

1. **归档完整性与元信息**
   - 用 `sha256sum --ignore-missing -c SHA256SUMS` 校验下载包。
   - 检查打包清单，确认只包含白名单内的运行时文件、通用默认图标与完整依赖许可证（`licenses/`）。
   - 使用 `go version -m` 核对三个目标二进制（`linux-amd64`、`linux-arm64`、`windows-amd64`）实际编译所用的 Go 版本与依赖校验和（`scripts/package-release.py` 只收集外部编译好的二进制，本身不执行编译）。
2. **服务端运行时验收（Linux / Windows）**
   - 确认首次启动、配置/内容热更新、写坏配置或坏内容时的旧版保留、优雅退出、第二实例互斥锁拒绝、重启后事件去重以及数据库与密钥恢复均工作正常。
   - 如验证 `linux-arm64`，需在原生 ARM64 环境实际运行，不能拿交叉编译成功代替运行验收。
3. **浏览器端交互验收**
   - 在桌面与移动端视口、浅色与深色模式下分别检查页面排版、列表与正文阅读量显示、Swup 切页单次事件上报、目录平滑滚动、图片灯箱及完全禁用 JS 时的可读性。

> [!NOTE]
> 本地测试与本地打包通过不代表远程 CI 或线上部署已经生效；任何关于线上环境、TLS 证书或云端构建的结论，都需要先查验对应平台的实际运行状态后再下判断。
