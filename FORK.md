# 本 fork 的增量：给 MCP `generate_image` 补上 /image 页面的选项

上游：[zexadev/gemini-web2api-go](https://github.com/zexadev/gemini-web2api-go) v4.34.1，MIT。
本仓库只加「生图选项」，不动文本 / 搜索 / 音乐 / 视频链路。

**基线为什么钉 v4.34.1**：2026-12 上游网页更新后，v4.26 基线自身也取不到图
（媒体生成成功但响应里没有 CDN 链接），且 v4.34.1 起要求 cookie 带 `OSID`（2026-11-20 起必需）。
`fork/image-options-4.26` 分支只是同补丁的留档，不建议部署。

## 加这三样

| 参数 | 类型 | 默认 | 作用 |
|---|---|---|---|
| `aspect` | `1:1` / `9:16` / `3:4` / `4:3` / `16:9` | **1:1** | 对应 /image 页面的画幅按钮；实测 16:9 → 2720×1530、9:16 → 1530×2720、1:1 → 2048×2048 |
| `transparent` | bool | false | 在 prompt 末尾追加「透明底」要求，并在结果里报告产物是否真带 alpha |
| `count` | 1–10 | 1 | **发 N 次独立请求**（服务端一次只回一张，与上游探针结论一致） |

调用示例（MCP）：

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

## 改了什么

| 文件 | 改动 |
|---|---|
| `internal/app/gemini.go` | `ModelConfig` 加 `ImageAspect` / `ImageCount` / `ImageTransparent`；请求体按 /image 形态写 `inner[55]` 与 `inner[0][9][6]`；生图请求的 `Referer` 改成 `/image`（含 authuser 路径与 XSRF 重试分支） |
| `internal/app/mcp_media.go` | 工具 schema 加三参数；`count` 循环；透明底 prompt 后缀；PNG alpha 检测 |
| `internal/app/mcp.go` | 解析并透传三参数 |
| `internal/app/image_options_test.go` | 纯函数单测：选项映射、请求整形、alpha 判定 |

协议细节与修复方法见 [docs/IMAGE-OPTIONS.md](docs/IMAGE-OPTIONS.md)。

## 为什么是 fork 而不是旁挂服务

- 沿用上游的 cookie 池、代理池、限流、管理面板，不为生图再养一份 cookie。
- MCP 工具名不变，客户端只多三个可选参数。
- 上游 MIT，改动集中在 3 个文件，升级时按 `git rebase upstream/main` 重放即可。

## 构建

需要 Go 1.21+。

```bash
go build -o gemini-web2api-plus .
```

## 运行（示例）

```bash
./gemini-web2api-plus \
  --port 8085 \
  --db ./data/gemini.db \
  --admin-token "$ADMIN_TOKEN" \
  --api-key "$API_KEY" \
  --proxy socks5h://127.0.0.1:7897
```

介质下载（`lh3.googleusercontent.com`）不走代理池，进程还要有 `HTTPS_PROXY=http://127.0.0.1:7897`。

## 测试

```bash
go test ./internal/app/ -run 'ImageAspect|ShapeImage|MediaHasAlpha' -count=1
```

单元测试只验证请求整形与 alpha 判定；真实出图需要登录态 cookie，会消耗账号额度（约 25 credits/张），
见 AGENT-SETUP.md 的验证步骤。

## 实测记录（2026-12-10，Firefox 整串 cookie 含 OSID）

| 参数 | 产物 |
|---|---|
| `aspect: "16:9"` | **2720×1530** JPEG，1.778 |
| `aspect: "9:16"` | **1530×2720** JPEG，0.562 |
| `aspect: "4:3"` / `"3:4"` | 出图成功（未逐张量尺寸） |
| 不传 `aspect` | 2048×2048（默认 1:1） |
| `transparent: true` + `aspect: "1:1"` | 8.0 MB **RGBA PNG**，`All images carry an alpha channel` |

已知怪癖：个别 prompt（如 "red ceramic mug … product shot"）上游会回
「image generation tool isn't available」，同一参数换措辞即成功。**这不是参数问题**，
是上游对某些内容走了拒绝路径却伪装成「工具不可用」；重试或改写 prompt 即可。

## 升级策略

```bash
git remote add upstream https://github.com/zexadev/gemini-web2api-go
git fetch upstream --tags
git rebase upstream/main     # 冲突只会在 gemini.go 的请求构造段
```

若上游后来原生支持画幅，直接丢弃本 fork 的对应补丁。

## 许可

上游 MIT，见 [LICENSE](LICENSE)。本仓库改动同样以 MIT 发布；`/image` 协议的字段来自
[mmmahne/nano-banana3-skill](https://github.com/mmmahne/nano-banana3-skill) 的逆向笔记（事实性数据，未复制其代码）。
