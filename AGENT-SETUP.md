# 给 AI agent 的接入说明

本仓库是 `gemini-web2api-go` 的 fork，额外提供 `/image` 生图选项（`aspect` / `transparent` / `count`）。
agent 需要做的只有三件事：**跑起来 → 导入 cookie → 把 MCP 端点注册进 harness**。

## 1. 跑起来

```bash
go build -o gemini-web2api-plus .

export ADMIN_TOKEN=$(openssl rand -hex 16)
export API_KEY=sk-gemini-local
export HTTPS_PROXY=http://127.0.0.1:7897
export HTTP_PROXY=$HTTPS_PROXY

./gemini-web2api-plus \
  --port 8085 \
  --db ./data/gemini.db \
  --admin-token "$ADMIN_TOKEN" \
  --api-key "$API_KEY" \
  --proxy socks5h://127.0.0.1:7897
```

- `--proxy` 是**上游请求**的出口；`HTTPS_PROXY` 是**产物下载**（`lh3.googleusercontent.com`）的出口。
  两者缺一，分别表现为「鉴权失败」和「取回 EOF」。
- 首次启动会自建 SQLite；`data/`、`*.db` 已被 `.gitignore` 排除。
- 用 **8085** 之类的新端口做验证，不要顶掉正在服务的实例（本机现有 8083）。

## 2. 常驻运行（systemd --user，推荐）

仓库提供 `scripts/serve.sh`：从仓库外的 env 文件读参数，自身不含任何凭证。

```bash
# 一次性准备（600 权限）
mkdir -p ~/.config/gemini-web2api && chmod 700 ~/.config/gemini-web2api
cat > ~/.config/gemini-web2api/env <<'EOF'
PORT=8083
ADMIN_TOKEN='<随机串>'
API_KEY='<本地 API key>'
PROXY='socks5h://127.0.0.1:7897'
HTTPS_PROXY='http://127.0.0.1:7897'
HTTP_PROXY='http://127.0.0.1:7897'
EOF
chmod 600 ~/.config/gemini-web2api/env
```

unit（`~/.config/systemd/user/gemini-web2api.service`）：

```ini
[Unit]
Description=Gemini Nano Banana MCP (gemini-web2api-plus, :8083)

[Service]
Type=simple
WorkingDirectory=%h/work/gemini-web2api-plus
ExecStart=%h/work/gemini-web2api-plus/scripts/serve.sh
Restart=on-failure
RestartSec=3
TimeoutStopSec=10

[Install]
WantedBy=default.target
```

```bash
systemctl --user daemon-reload
systemctl --user enable --now gemini-web2api.service
systemctl --user status gemini-web2api.service
journalctl --user -u gemini-web2api.service -f
```

- 崩溃自动重启（实测 `kill -9` 后 2 秒拉起）。
- WSL 已开 `systemd=true`，且 `Linger=yes`：**WSL 实例启动后自动运行**。
  注意 WSL 实例本身要有人启动（打开终端/Windows 计划任务）；要求「Windows 开机即跑」
  需再加一个计划任务执行 `wsl.exe -d <distro> -u <user> --exec /bin/true`。
- 手动前台跑：`scripts/serve.sh`（同样读 env 文件）。

## 3. 导入 cookie（必须登录态）

生图、3.1 Pro、思考档都要 Google 账号 cookie；匿名会被静默降级。

1. 在 **Firefox** 登录 `gemini.google.com`。
2. **整串复制**所有 cookie（F12 → 网络 → 任一 `gemini.google.com` 请求 → 请求头 `Cookie`），
   最少 9 项：`SID` `HSID` `SSID` `APISID` `SAPISID` `__Secure-1PSID` `__Secure-1PSIDTS`
   `__Secure-1PSIDCC` **`OSID`**。
   - `OSID` 自 **2026-11-20** 起是必需项，缺了会被 302 到 Google 登录页；面板逐项模式的旧清单会漏掉它。
   - Chrome 导出的值会因设备绑定在 `RotateCookies` 返回 401，日志会直接提示改用 Firefox。
3. 写入 cookie 池（管理面板或 admin API）：

```bash
curl -s -X POST http://127.0.0.1:8085/admin/api/cookies \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"cookies":"<导出的 JSON 或 key=value; …>","label":"firefox"}'
```

4. 检查：`GET /admin/api/cookies` 里 `health` 为 `ok`、`fail_count` 为 0。
5. **不要在浏览器里退出 Gemini 登录**，否则凭证立即作废。

## 4. 注册 MCP

### Claude Code

```bash
claude mcp add --transport http gemini-image http://127.0.0.1:8085/mcp \
  --header "Authorization: Bearer sk-gemini-local"
```

注册后 `claude mcp list` 应显示 `gemini-image … ✔ Connected`；新开会话才会加载工具。

### DSH（cordis.patch.yml）

```yaml
- id: mcp-gemini-image
  serverName: gemini-image
  transport: streamable-http
  url: http://127.0.0.1:8085/mcp
  headers:
    Authorization: Bearer sk-gemini-local
  toolCallTimeoutMs: 300000
```

`dsh-skills-mcp-manager` 的 `toolFilters` 放行 `generate_image`
（需要搜索/音乐/视频时再加 `web_search` / `generate_music` / `create_video_task` / `get_video_status`）。
改完要重启 `dsh-web`。

## 5. agent 怎么用

| 需求 | 工具 | 关键参数 |
|---|---|---|
| 文生图 | `generate_image` | `prompt`，可选 `aspect` |
| 参考图改图 | `generate_image` | `prompt` + `image_urls`（data URL / http，最多 14 张） |
| 固定画幅出 2K | `generate_image` | `aspect: "16:9"` 等五档 |
| 透明底 / 抠图 | `generate_image` | `transparent: true`，看结果里的 alpha 报告 |
| 一次多张变体 | `generate_image` | `count: 2..10`（= N 次独立请求，按张扣额度） |
| 联网搜索 | `web_search` | `query` |

约定：

- 产物以 MCP 原生 `image` 内容返回（base64 + mimeType），**不要把 base64 再复述到正文**。
- 透明底是「prompt 要求 + 事后检查」，不是硬开关；返回 `WARN ... no alpha channel` 时换措辞重试一次即可。
- 一张图约 25 credits，额度按账号日更；批量前先 `GET /admin/api/quota`（或面板）看余额。

## 6. 验证（改完必须跑）

```bash
# 1) 工具在
curl -s -X POST http://127.0.0.1:8085/mcp \
  -H "Authorization: Bearer $API_KEY" \
  -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}'

# 2) 真出一张 16:9
#    （initialize → tools/call generate_image，参数见 FORK.md）
```

验收标准：返回 `content[].type == "image"`，PNG/JPEG 长宽比约 16:9；
日志里出现 `[media] 取回 N 份产物`。**这一步会花额度，需账号主人确认。**

### 当前验证进度（2026-12-10 22:52 本地）

| 项 | 结果 |
|---|---|
| 构建 / `go vet` | ✅ |
| 单测（请求整形、选项映射、alpha 判定） | ✅ |
| MCP `tools/list` 三参数可见 | ✅ |
| 文本链路（登录态） | ✅ 回 `OK` |
| 真出图 16:9 / 9:16 / 默认 / 透明底 | ✅ 见 FORK.md「实测记录」 |

注意：

1. 上游网页是 `boq_gemini-web-uiserver_20261209.12_p0`。**未打补丁的 v4.26 已取不到图**
   （媒体生成成功但响应里没有 CDN 链接），基线必须是 v4.34.1。
2. cookie 必须含 `OSID`。Firefox 打开一次 `gemini.google.com` 就会写入；WSL 下可直接从
   `cookies.sqlite` 读，不必手动导出（见下）。
3. 个别 prompt 会得到「image generation tool isn't available」，换措辞重试，不是参数错。

### 从 WSL 直读 Firefox cookie（省掉手工导出）

```bash
P=/mnt/c/Users/<WindowsUser>/AppData/Roaming/Mozilla/Firefox/Profiles/<profile>
cp "$P/cookies.sqlite" "$P/cookies.sqlite-wal" "$P/cookies.sqlite-shm" /tmp/fx/
python3 - <<'PY'   # 读出后只写文件，不打印值
import sqlite3
db=sqlite3.connect('/tmp/fx/cookies.sqlite')
rows=db.execute("select host,name,value from moz_cookies "
                 "where host in ('.google.com','gemini.google.com','.gemini.google.com')").fetchall()
seen={}
for _,n,v in rows: seen.setdefault(n,v)
open('/tmp/fx/cookie.txt','w').write('; '.join(f'{k}={v}' for k,v in seen.items()))
PY
chmod 600 /tmp/fx/cookie.txt
```

Firefox 开着也能读（复制快照）；若 `OSID` 不存在，先在 Firefox 打开一次 Gemini 再读。

## 7. 回退

- 生产仍用原版 8083；新端口验证通过后再切。
- 出问题先看日志：`[cookie]` = 凭证，`[rotate]` = 轮转/限流，`[media]` = 产物下载。
- 协议字段失效的修法见 [docs/IMAGE-OPTIONS.md](docs/IMAGE-OPTIONS.md)。

## 8. 安全

- `API_KEY` / `ADMIN_TOKEN` / cookie / `data/*.db` 都不入库；只放环境变量或本机文件。
- 管理面板默认只监听本机；需要外露时先加反代与鉴权。
