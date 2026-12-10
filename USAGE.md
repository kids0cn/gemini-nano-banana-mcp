# Gemini Nano Banana MCP 使用说明

把 `gemini.google.com` 网页端反代成 **MCP 工具 + OpenAI 兼容 API**，并在上游
[gemini-web2api-go](https://github.com/zexadev/gemini-web2api-go)（v4.34.1，MIT）的基础上
补全了 **Nano Banana 生图选项**：画幅、透明底、多张。

无需 Google API key，用自己账号的网页登录态（cookie）即可。单 Go 二进制，
自带 cookie 池、代理池、管理面板。

## 能做什么

| 能力 | 说明 |
|---|---|
| 生图 | `generate_image`：文生图、参考图改图 |
| 画幅 | `aspect`：`1:1`（默认）/ `9:16` / `3:4` / `4:3` / `16:9`，2K 档 |
| 透明底 | `transparent: true`，返回 RGBA PNG 并报告是否真有 alpha |
| 多张 | `count: 1..10`，按 N 次独立请求计 |
| 参考图 | `image_urls`：data URL 或 http(s) 链接 |
| 搜索 | `web_search`：Gemini 联网搜索（匿名可用） |
| 音乐 / 视频 | `generate_music` / `create_video_task` + `get_video_status` |
| 文本 | `/v1/chat/completions`，走同一套登录态 / 代理池 / 限流 |

实测尺寸（2026-12-10）：`16:9 → 2720×1530`、`9:16 → 1530×2720`、默认 `1:1 → 2048×2048`。

## 快速开始

需要 Go 1.21+。

```bash
git clone https://github.com/<you>/gemini-nano-banana-mcp.git
cd gemini-nano-banana-mcp
go build -o gemini-web2api-plus .

export ADMIN_TOKEN=$(openssl rand -hex 16)
export API_KEY=sk-local
export HTTPS_PROXY=http://127.0.0.1:7897   # 产物下载出口（按需）
export HTTP_PROXY=$HTTPS_PROXY

./gemini-web2api-plus \
  --port 8083 \
  --db ./data/gemini.db \
  --admin-token "$ADMIN_TOKEN" \
  --api-key "$API_KEY" \
  --proxy socks5h://127.0.0.1:7897        # 上游请求出口（按需）
```

打开 `http://127.0.0.1:8083/admin` 导入 cookie，或：

```bash
curl -X POST http://127.0.0.1:8083/admin/api/cookies \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"label":"firefox","cookie":"SID=...; HSID=...; ...; OSID=..."}'
```

**cookie 要求**（2026-11 起）：整串复制，至少包含
`SID HSID SSID APISID SAPISID __Secure-1PSID __Secure-1PSIDTS __Secure-1PSIDCC OSID`。
`OSID` 缺了会被 302 到登录页。用 Firefox 打开过 `gemini.google.com` 再导出最省事；
Chrome 导出的值可能因设备绑定在 `RotateCookies` 返回 401。

## 接入 MCP

### Claude Code

```bash
claude mcp add --scope user --transport http nano-banana \
  http://127.0.0.1:8083/mcp \
  --header "Authorization: Bearer $API_KEY"
```

### DSH / 其它客户端

```yaml
- id: mcp-nano-banana
  serverName: nano-banana
  transport: streamable-http
  url: http://127.0.0.1:8083/mcp
  headers:
    Authorization: Bearer sk-local
  toolCallTimeoutMs: 300000
```

## 调用示例

```json
{
  "name": "generate_image",
  "arguments": {
    "prompt": "仓库巷道场景，蓝黄横梁货架，叉车在巷道内",
    "aspect": "16:9",
    "transparent": false,
    "count": 1
  }
}
```

返回：MCP 原生 `image` 内容（base64 + mimeType），另带一行文字说明产物数量 /
是否带 alpha。**不要**把 base64 再复述进正文。

- 透明底：`transparent: true`，若结果里出现 `WARN ... no alpha channel`，换措辞重试一次。
- 个别 prompt 会得到「image generation tool isn't available」，这是上游拒绝的伪装，
  换措辞即可，不是参数错误。
- 额度：约 25 credits/张，按账号日更。

## 与上游的差异

只动生图链路（3 个文件）；文本 / 搜索 / 音乐 / 视频 / 面板 / cookie 池均沿用上游。
细节与协议逆向笔记见 [FORK.md](FORK.md)、[docs/IMAGE-OPTIONS.md](docs/IMAGE-OPTIONS.md)。

## 文档索引

| 文档 | 内容 |
|---|---|
| [AGENT-SETUP.md](AGENT-SETUP.md) | AI agent 接入：cookie、MCP 注册、验证、回退 |
| [FORK.md](FORK.md) | 本 fork 改了什么、实测记录、升级策略 |
| [docs/IMAGE-OPTIONS.md](docs/IMAGE-OPTIONS.md) | `/image` 协议字段与失效排查 |
| [STATUS.md](STATUS.md) | 当前状态快照（能跑的 / 未验的 / 缺口） |
| [README.md](README.md) | 上游完整文档（模型、面板、配置、接口） |

## 许可与来源

- 上游：MIT，[zexadev/gemini-web2api-go](https://github.com/zexadev/gemini-web2api-go)
- `/image` 协议事实来源：[mmmahne/nano-banana3-skill](https://github.com/mmmahne/nano-banana3-skill)
  的逆向笔记（未复制代码）
- 本仓库同样以 MIT 发布，见 [LICENSE](LICENSE)

> 本项目驱动的是 Gemini 网页端，不是官方 API；Google 改版时可能失效，
> 请用自己的账号并遵守 Google 的服务条款。
