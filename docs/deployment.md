# Linux 部署、备份与升级

BloGo 的 Linux 正式包已经把 Go 运行时、Goldmark/Chroma、SQLite 与时区数据库全部静态编译进单个 `blog` 二进制中。服务器上**不需要**安装 Go、Node.js、Python 或独立数据库服务。

## 1. 下载校验与本机试运行

前往 GitHub Releases 下载与你服务器架构匹配的正式包（`linux-amd64` 或 `linux-arm64`）以及同版本的 `SHA256SUMS`，先核对校验和再解压：

```sh
sha256sum --ignore-missing -c SHA256SUMS
tar -xzf BloGo-vX.Y.Z-linux-amd64.tar.gz
cd BloGo-vX.Y.Z-linux-amd64
```

进入解压目录后，先完成基础配置：

1. 编辑 `config.yaml`，把 `server.base_url` 改为你准备绑定的正式域名（例如 `https://blog.example.com`）。
2. 编辑 `content/site.yaml`，设置站点标题、副标题、Logo/Favicon、分类与标签。

保存后可以先试运行验证一下：

```sh
./blog serve
```

默认会在 `127.0.0.1:25646` 启动监听，并在当前目录首次创建私有的 `data/`（包含首个发布版本、SQLite 统计数据库和访客密钥）。确认没有报错后按 `Ctrl+C` 停止试运行。

> [!NOTE]
> 同一份 `data/` 目录同一时间只允许一个 BloGo 实例持有 `run.lock`，第二实例启动会被直接拒绝。

## 2. 注册专用系统账号与 systemd 服务

推荐把程序固定安装在 `/opt/blogo`，由无登录权限的系统账号 `blogo` 运行。**文章和配置仍然由你的管理员账号维护，`blogo` 账号只需要读取内容、写入 `data/`。**

确认终端仍停留在解压包根目录（能看到 `blog`、`config.yaml` 和 `content/`），使用有 `sudo` 权限的账号一次性执行以下命令（如果刚才试运行已经生成了 `data/`，会一并迁移并修正属主）：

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

看到 `BloGo listening on http://127.0.0.1:25646 ...` 后按 `Ctrl+C` 退出日志跟踪，服务会在后台持续运行。

### 日常修改与权限提醒

- **编辑文章或站点配置**：使用 `sudoedit /opt/blogo/content/posts/xxx.md`，或者把 `/opt/blogo/content` 授权给你日常使用的维护账号即可，不需要切换成 `blogo` 账号，也不用让 `blogo` 对文章目录有写权限。
- **自定义路径**：[deploy/blogo.service](../deploy/blogo.service) 开启了 `ProtectSystem=strict`，默认只放行 `/opt/blogo/data` 的写权限。如果你修改了 `config.yaml` 里的 `paths.data`，务必同步修改 `blogo.service` 的 `ReadWritePaths=` 并执行 `sudo systemctl daemon-reload`。
- **热更新与重启**：修改 `build.scan_interval`、`build.keep_releases`、`build.strict_links`、`stats.*` 或 `server.trusted_proxies` 会自动热更新；修改 `server.listen_addr`、`server.base_url`、`timezone` 或 `paths.*` 需要执行 `sudo systemctl restart blogo`。

## 3. 配置反向代理与 HTTPS

BloGo 本身只监听本地回环地址，域名绑定和 TLS 证书交给前置的 Nginx / OpenResty / Caddy 处理。所有请求直接透传给同一个后端端口 `127.0.0.1:25646` 即可——目录跳转、别名通配重定向、404、静态缓存控制和统计接口都由 BloGo 自己负责，反代层无需再额外配置重定向 map 或统计 alias。

仓库中附带了一份开箱即用的示例 [deploy/nginx.conf.example](../deploy/nginx.conf.example)，配置时请留意以下三点：

1. 将示例中的 `upstream` 与 `server` 放到 Nginx 的 `http { ... }` 上下文中（例如放入独立站点配置文件由 `http` 块 include）。其中 `keepalive 16` 表示每个 Nginx worker 最多缓存 16 条到 BloGo 的空闲长连接（配合 `proxy_http_version 1.1` 与清空 `Connection` 头），不是总并发上限。
2. 确保反代对外提供服务的域名/协议与 `config.yaml` 中的 `server.base_url` 完全一致。
3. 如果反代和 BloGo 不在同一台机器上，请在 `server.trusted_proxies` 中填写反向代理的明确 IP 或 CIDR（**不要填 `0.0.0.0/0` 或 `::/0`**），这样才能正确提取访客真实 IP 并隔离来源限流。

修改 Nginx 配置后先测试语法再重载：

```sh
sudo nginx -t && sudo systemctl reload nginx
```

> [!CAUTION]
> **切勿将 `/opt/blogo/data` 或 `/opt/blogo` 整个目录设为 Nginx 的 `root`！** `data/` 中存放着统计数据库、HMAC 访客密钥与离线私有报告，只能由 BloGo 内部按白名单暴露当前 `public/` 和公开统计接口。

## 4. 备份与恢复

### 可靠的冷备份（推荐）

最稳妥的方式是在停服窗口整体打包你的数据：

```sh
sudo systemctl stop blogo
sudo tar -czf blogo-backup-$(date +%F).tar.gz -C /opt/blogo config.yaml content data
sudo systemctl start blogo
```

### 在线备份注意事项

如果希望不停服备份统计数据库，必须使用 SQLite 官方提供的在线备份 API 或 `VACUUM INTO` 语句生成一致快照，**绝不能直接 `cp` 正在运行写入中的 `stats.db`**（否则会丢掉 WAL 日志或造成库文件损坏）。

> [!IMPORTANT]
> **`data/statistics/stats.db` 与 `data/statistics/visitor.key` 必须来自同一次备份！** 如果已有非空数据库但缺失原 `visitor.key`，BloGo 会直接拒绝启动以防 UV 算法失效，不会悄悄生成新密钥糊弄过去。

### 从备份恢复

先停止服务，将同一份备份中的 `config.yaml`、`content/` 和 `data/` 完整还原到 `/opt/blogo/`，确认 `data/` 目录及内部文件属主为 `blogo:blogo`（权限 `0700`）后再启动服务。

## 5. 原位升级

BloGo 推荐在 `/opt/blogo` 原地升级程序和默认主题资源，这样可以保持所有内容、统计数据与 systemd 路径原封不动：

1. 下载新版本包并校验 `SHA256SUMS`，先**解压到一个临时目录**，对照该版本的 Release Notes 检查是否有新的配置说明。
2. 停止服务并完整备份当前的 `/opt/blogo`：
   ```sh
   sudo systemctl stop blogo
   sudo cp -a /opt/blogo /opt/blogo.bak.$(date +%F)
   ```
3. 从临时解压目录把新版程序和默认资源覆盖到 `/opt/blogo/`（保留执行权限）：
   - 替换 `blog` 二进制文件
   - 完整替换默认 `templates/`、`static/`、`docs/`、`deploy/`、`README.md` 与 `LICENSE`（如果你之前改过默认模板或静态资源，升级后请参考备份自行合并）
4. **原样保留** `/opt/blogo/` 下的 `config.yaml`、`content/` 和 `data/`（如新版有必需的配置变更，手动按需增补即可）。
5. 启动服务并检查日志与站点访问：
   ```sh
   sudo systemctl start blogo
   sudo journalctl -u blogo -n 50 --no-pager
   ```

> [!WARNING]
> **千万不要把新版压缩包直接覆盖解压到 `/opt/blogo`！** 压缩包里带有示例 `config.yaml` 与示例 `content/`，直接覆盖解压会毁掉你的线上配置和博客文章。

若新版提供了更新的 `deploy/blogo.service`，请合并变更后执行 `sudo systemctl daemon-reload` 再重启。

### 人工回滚网页版本

如果某次内容或升级需要回退到之前生成的网页快照，先停止服务，核对 `data/releases/` 中保留的旧版目录（包含 `public/` 与 `meta/`），用同目录临时符号链接原子替换 `data/current` 指向旧版本，同时把 `content/` 与代码恢复到对应版本后再启动服务——避免服务启动扫描后又用新文章覆盖了刚回滚的旧快照。

## 6. Windows 预览包使用说明

Windows 发行包标注为 `-preview.zip`，主要面向本地写作预览与离线构建导出（因为正式 `serve` 依赖 Linux 的原子符号链接切换，所以只开放了 Linux 入口）：

- **启动本地预览**：
  ```powershell
  .\blog.exe dev
  ```
  如需更换端口，可指定 `--listen 127.0.0.1:8080`。预览模式会在 `data/dev/` 下维护独立的快照与统计，不会动到其他数据；草稿文章可见但不会记录统计事件。
- **导出静态文件**：
  ```powershell
  .\blog.exe build --output output/site
  ```
  生成可用于独立托管或人工检查的 `public/` 与 `meta/` 目录。
