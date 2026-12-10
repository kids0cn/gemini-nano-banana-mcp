# 项目状态

> 最后更新 2026-12-10 · 回答「现在什么状态」。用法见 [AGENT-SETUP.md](AGENT-SETUP.md)，增量见 [FORK.md](FORK.md)。

## 能跑的

- `go build` → 单二进制 `gemini-web2api-plus`（基线 v4.34.1 + 生图选项）
- `go test ./internal/app/ -run 'ImageAspect|ShapeImage|MediaHasAlpha'` → 全绿
- 空库启动 8085，MCP `tools/list` 能看到 `generate_image` 的 `aspect` / `count` / `transparent`
- 文本链路、cookie 池、面板：沿用上游，未改动

## 写了没验

- **真出图（含 16:9）没验过**。阻塞在 cookie：v4.34.1 要求 `OSID`，现有池里是 2026-10-26 导入的 8 项，缺它。
- `transparent` 只是 prompt 要求 + alpha 事后检查，模型是否照做未知。
- `count > 1` 的循环路径没跑过真请求。

## 硬件 / 环境缺口

- 无 GPU 需求（走网页反代）。
- 账号额度：一张图约 25 credits；日额度以账号为准。
- WSL 内需两条出口：上游请求走 `--proxy`，产物下载走 `HTTPS_PROXY`。

## 影响决策的事实

1. **v4.26 基线已经不能用了**：2026-12 网页更新后，未打补丁的 v4.26 也取不到图
   （`媒体生成成功但响应里没有 CDN 链接`）。必须 v4.34.1。
2. **cookie 必须重导**：Firefox 整串复制，含 `OSID`；Chrome 导出会因设备绑定 401。
3. **本机 8083（v4.26）的生图现在也是坏的**，与本 fork 无关；文本/搜索仍正常。
   换 4.34.1 之前要先准备好带 `OSID` 的 cookie，否则连登录态都没有。

## 下一步

1. 用 Firefox 重新导出 cookie（含 `OSID`）→ 导入 8085 的池
2. 跑一次 `generate_image`，`aspect: "16:9"`，确认产物约 2720×1530、日志 `[media] 取回 N 份产物`
3. 通过后再决定是否把 8083 切到本二进制
4. 把 MCP 注册进 Claude Code / DSH（命令见 AGENT-SETUP.md）
