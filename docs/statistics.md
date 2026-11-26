# 统计与隐私说明

BloGo 内置轻量、隐私优先的访问统计能力，不依赖第三方统计脚本或浏览器 Cookie：

- 数据采集接口（`POST /api/events`）与公开计数接口（`/data/stats.json`）直接由 `blog serve` 在同进程内提供。
- 统计数据库、密钥与报告统一保存在私有 `data/` 目录下：
  - `data/statistics/stats.db`：SQLite 数据库
  - `data/statistics/visitor.key`：32 字节本地持久密钥
  - `data/private/report.html`：离线私有分析报告（不通过 HTTP 提供）
- 本地 `dev` 预览使用独立的 `data/dev/` 目录，完全不混入正式统计，且草稿页不采集事件。

## 汇总与去重原理

统计数据库使用 SQLite WAL 模式（5 秒 `busy_timeout`、单写连接），确保高并发下安全写入。每次有效浏览的事件幂等标记、每日访客标记、站点 PV/UV、逐页 PV、来源统计与可选明细都在**同一个短事务**内提交，任何一步出错整笔回滚。

- **无 Cookie 每日 UV 去重**：浏览器生成临时的 32 位十六进制 `visitor_id`；服务端并不保存这个原始 ID，也不按 IP 去重，而是用本地密钥按站点日期计算 `HMAC-SHA256(key, day + NUL + visitor_id)` 的 32 字节摘要。
- **密钥与数据库同源**：`visitor.key` 首次创建后会一直复用。数据库中的 7 天 / 30 天 UV 是按日去重 UV 之和。
- **不绑定文章外键**：文章 URL 改名后只要稳定 `id` 没变，历史统计就能延续。
- **平滑迁移**：当前使用 schema 版本 2（旧版 schema 1 会在单事务内自动迁移并保留全部历史汇总和去重记录；遇到未知 schema 或缺少密钥的非空库会直接报错拒绝启动）。

## 采集协议、可信代理与限流

浏览器在页面首次可见时向 `POST /api/events` 上报一次事件（Swup 无刷新切换后的每次有效页面访问也会各自触发一次）：

- **严格五字段 JSON（上限 2 KiB）**：只接受 `v`、`event_id`、`page_id`、`visitor_id`、`referrer_host` 五个字段，存在未知字段、重复字段或空值直接拒绝。
- **来路脱敏**：只保留来路域名的主机名（站内跳转记为 `internal`，无来源记为 `direct`），不保存完整的来源 URL、查询参数或锚点。
- **防错计与防伪造**：请求必须符合当前构建清单（Manifest）且来自本站 origin，已关闭统计或草稿页均拒收；如果访客快速切页，上一页延迟到达的事件脚本无法把浏览量算到新页面上。
- **可信代理 IP 提取**：只有直连对端命中 `server.trusted_proxies` 时才会解析 `X-Forwarded-For`（从右向左跳过可信代理，取最近的不可信节点），不允许客户端自己在 JSON 里伪造 IP。
- **双层限流保护**：保留全局限流（突发 200、每秒 100），并叠加按来源 IP 的独立令牌桶（突发 40 次、每秒补充 20 次，最多追踪 4096 个活跃桶、空闲 10 分钟回收）。

## 可选详细访问明细

默认情况下详细明细处于关闭状态（`stats.details.enabled: false`），只统计汇总数据。

开启 `stats.details.enabled: true`（默认保留期 `stats.details.retention: 168h`）后，新入库的每个有效事件会在同一事务中额外记录：

- 服务端时间戳、事件 ID、稳定页面 ID，以及浏览发生时的规范 URL 与页面标题
- 经过可信代理规则解析的客户端 IP、来源主机名与当日访客摘要
- 截断在 512 字节以内的 `User-Agent`，以及 `Accept-Language` 中优先级最高的语言
- 由本地 [go-useragent](https://github.com/medama-io/go-useragent) 解析的粗粒度浏览器、操作系统与设备分类（无法识别时记为 `Unknown`）

> [!NOTE]
> 详细模式仅记录上述基础请求属性，**不做浏览器指纹探测、IP 地理定位、会话时长、滚动深度或点击热图追踪**。

控制开关与保留期的热更新规则：

- 关闭开关后立即停止新增明细，既有明细按保留期到期自然清理，不会删掉每日汇总；重新开启不会回填历史记录。
- 缩短 `stats.details.retention` 后，会在下一次定期清理时清除超出新期限的旧记录。
- 仍在保留期内的明细记录同时参与事件幂等去重，避免 `event_retention` 过期后同一事件被重复入库。

## 公开计数与离线报告

| 产物 | 访问方式 | 包含内容 |
| --- | --- | --- |
| **公开 JSON (`/data/stats.json`)** | HTTP 公开端点 | 仅输出当前 Manifest 允许公开的文章/页面累计阅读数，以及近 30 天热门文章排行。**绝不包含 IP、UA、语言、访客摘要、Unlisted 页面数据或访问明细** |
| **离线报告 (`data/private/report.html`)** | 仅磁盘读取（需取回本地打开） | 展示全站总览、每日 PV/UV 趋势、来路分布、逐页排行，以及开启明细后最近最多 1000 条流水与保留总数（所有请求头文本均经 HTML 转义） |

页面上的阅读量在拿到有效 `0` 值时会正常显示 `0`；如果关闭了全局统计、文章设置了 `stats: false`，或请求失败，阅读数与热门列表会自动保持隐藏。

## 备份与恢复注意

- **冷备份（推荐）**：停掉服务后整体备份 `config.yaml`、`content/` 与整个 `data/`（含 `stats.db`、WAL 辅助文件和 `visitor.key`）。
- **在线备份**：如不停机备份，请使用 SQLite backup API 或 `VACUUM INTO`，不要直接复制正在写入的主库文件。
- **禁止仅恢复单文件**：`stats.db` 与 `visitor.key` 必须来自同一套备份。遇到数据库异常或密钥缺失时应从原备份还原，切勿删掉密钥重新生成。

相关设计参考：[SQLite WAL 模式](https://www.sqlite.org/wal.html) · [SQLite 在线备份](https://www.sqlite.org/backup.html)。
