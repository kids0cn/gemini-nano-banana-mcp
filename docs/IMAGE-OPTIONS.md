# /image 生图协议：画幅、格式、张数

> 事实来源：[mmmahne/nano-banana3-skill](https://github.com/mmmahne/nano-banana3-skill)
> 的 `references/web-protocol.md`（2026-12-09 从网页 bundle
> `boq_gemini-web-uiserver_20261208.07_p0` 逆向 + 实测）。
> 本文只记字段与修复方法，不复制其代码。`/image` 与 `/app` 是同一个 RPC，
> 差别只在下面几个槽位和 `Referer`。Google 改版后按「失效排查」重抓即可。

## 请求差异

RPC：`POST /_/BardChatUi/data/assistant.lamda.BardFrontendService/StreamGenerate`
（`f.req = [null, "<inner JSON>"]`，JSPB 字段 N 在列表下标 N-1）。

| 位置 | 值 | 含义 |
|---|---|---|
| `inner[49]` | `14` | `FEATURE_MODE_IMAGE_GENERATION`（深度研究=1，视频=11，音乐=21） |
| `inner[55]` | `[[<aspect option id>, 65]]` | composer 选项；65 = Format.Image |
| `inner[0][9][6]` | `[null, [null, "<比例>", 2, 1]]` | 比例字符串 / 格式 / 张数 |
| header `Referer` | `https://gemini.google.com/image` | 有 authuser 时 `.../u/N/image` |

不传画幅时 `inner[55]` 只放 `[65]`，`inner[0][9][6][1][1]` 为 `null`，由服务端默认。

## 选项 id（抓包）

| 选项 | 值 |
|---|---|
| 画幅 9:16 / 3:4 / 1:1 / 4:3 / 16:9 | 59 / 60 / 61 / 62 / 63 |
| 格式 GIF / Image | 64 / **65（只用这个）** |
| 张数 1..10 | 70..79（**服务端仍只回一张**） |

## 实测行为

- **格式必须是 Image（2）**：`format=1`（GIF）时模型会回答「Your GIF is ready!」，
  但产物不是 `gemini-webapi` 能解析的静态图；同一请求混用 GIF 还会让模型声称没有生图工具。
- **张数选项不生效**：所以 `count` 在代码里是循环发 N 次独立请求
  （`mcp_generate_media` → `for i := 0; i < count; i++`）。
- **透明底不是独立字段**：`transparent=true` 只是在 prompt 末尾追加一句
  「Output a PNG with a real alpha channel: …」，产物回来后检查 PNG IHDR 颜色类型
  （4=灰度+alpha，6=RGBA）。模型可能不照做，结果里会带 `WARN ... no alpha channel`。
- **比例槽不能为空**：`inner[0][9][6][1][1] = null` 时上游回「image generation tool isn't
  available」，所以客户端不传比例时默认发 `1:1`（2026-12-10 实测）。
- **2K 档尺寸**（实测）：16:9 → 2720×1530，9:16 → 1530×2720，1:1 → 2048×2048。
- **拒绝会伪装成「工具不可用」**：个别 prompt 会得到
  「I don't have access to an image generation tool…」，换措辞即成功，不是参数错误。
- 生图回复正文里会出现 `http://googleusercontent.com/image_generation_content/0_N` 占位链，
  这是网页放图用的，不是可访问链接；上游已按此判定「真的出图了 / 被拒绝」。

## 代码落点

| 位置 | 作用 |
|---|---|
| `internal/app/gemini.go` `shapeImageRequest` | 写 `inner[55]` 与 `inner[0][9][6]` |
| `internal/app/gemini.go` `imageAspectOption` | 画幅 → 选项 id |
| `internal/app/gemini.go` `streamGenerateWithFiles` | `mc.Tool == toolImage` 时调用整形；`Referer` 改 `/image` |
| `internal/app/mcp_media.go` `mcpGenerateMedia` | 参数、循环、透明底后缀与 alpha 报告 |
| `internal/app/mcp_media.go` `mediaHasAlpha` | PNG alpha 判定 |

## 失效排查（Google 改版时）

1. 先确认文本对话还能用：`/v1/chat/completions` 正常 = cookie / 代理没问题。
2. 浏览器打开 `gemini.google.com/image`，DevTools → Network，发一次图，复制
   `StreamGenerate` 的 `f.req`，与上表逐项对比 `inner[49]`、`inner[55]`、`inner[0][9]`
   和 `Referer`。
3. 在网页 JS bundle 里搜 `FEATURE_MODE_IMAGE_GENERATION`、`"9:16"`、`StreamGenerate`
   找当前常量，更新 `imageAspectOption` / `shapeImageRequest`。
4. 上游若已原生支持这些字段，删本 fork 的补丁，直接用上游。

## 验证状态

- 2026-12-10：单元测试覆盖请求整形与 alpha 判定，`go test` 通过；MCP schema 可见
  `aspect` / `count` / `transparent`。
- 2026-12-10 22:52（本地）：Firefox 整串 cookie（含 `OSID`）导入后**真出图通过**：
  16:9 → 2720×1530、9:16 → 1530×2720、默认 → 2048×2048、
  `transparent` → 8.0 MB RGBA PNG 且 alpha 检查通过；四种非默认比例均返回 `image`。
- 同日发现：上游网页更新后 **v4.26 基线自身已取不到图**（与补丁无关）；
  v4.34.1 要求 cookie 带 `OSID`。
