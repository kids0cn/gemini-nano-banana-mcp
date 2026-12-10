# 项目状态

> 最后更新 2026-12-10 22:52（本地）· 回答「现在什么状态」。用法见 [AGENT-SETUP.md](AGENT-SETUP.md)，增量见 [FORK.md](FORK.md)。

## 能跑的

- `go build` → 单二进制 `gemini-web2api-plus`（基线 v4.34.1 + 生图选项）
- `go test ./internal/app/ -run 'ImageAspect|ShapeImage|MediaHasAlpha'` → 全绿
- 空库启动 8085，MCP `tools/list` 能看到 `generate_image` 的 `aspect` / `count` / `transparent`
- 文本链路：Firefox cookie 导入后回 `OK`
- **真出图（2026-12-10 22:52 实测）**：
  - `16:9` → 2720×1530 JPEG
  - `9:16` → 1530×2720 JPEG
  - 不传比例 → 2048×2048（默认 1:1）
  - `transparent` + `1:1` → 8.0 MB RGBA PNG，alpha 检查通过
  - `4:3` / `3:4` 也出图成功

## 写了没验

- `count > 1` 的循环只跑过代码路径，没跑过真实多张（额度考虑）。
- 透明底只验了一种 prompt；模型不保证每次都照做。
- 从 Firefox 直读 cookie 的脚本在文档里给了，但这次是手工复制 DB 后跑的。

## 硬件 / 环境缺口

- 无 GPU 需求（走网页反代）。
- 额度：约 25 credits/张；日额度以账号为准。
- WSL 需两条出口：上游请求 `--proxy`，产物下载 `HTTPS_PROXY`。
- Firefox profile 里的 Google 会话要**近期打开过** gemini.google.com，否则没有 `OSID`。

## 影响决策的事实

1. **v4.26 基线已不能用**：2026-12 网页更新后，未打补丁的 v4.26 也取不到图
   （`媒体生成成功但响应里没有 CDN 链接`）。必须 v4.34.1。
2. **cookie 必须含 `OSID`**（2026-11-20 起）。本机 Firefox 的会话在 2026-12-10 22:43 刷新后已带。
3. **本机 8083（v4.26）的生图现在也是坏的**，与本 fork 无关；文本/搜索仍正常。
4. 个别 prompt 会回「image generation tool isn't available」，换措辞即可 —— 不是参数问题。

## 当前部署（2026-12-10 23:22 本地）

- **8083 已切到本 fork**（旧 v4.26 进程已停；`~/opt/gemini-web2api/` 保留可回滚）
- **systemd --user 单元 `gemini-web2api.service` 已启用**：`ExecStart=scripts/serve.sh`，
  `Restart=on-failure`；实测 `kill -9` 后 2 秒自动拉起
- 参数与密钥在 `~/.config/gemini-web2api/env`（600），仓库内无凭证
- WSL 已开 `systemd=true` + `Linger=yes`，WSL 实例启动即自动运行；Windows 开机自启需另加计划任务
- DSH 的 `mcp-gemini` 配置未动：同端口、同 `API_KEY`，`tools/list` 已验证
- Claude Code 已注册 user-scope MCP **`nano-banana`** → `http://127.0.0.1:8083/mcp`
- 生图偏好写进 `~/.claude/CLAUDE.md`「生图（本机 MCP）」：优先 MCP，失败才退 `generate-image` skill
- 公开仓库：<https://github.com/kids0cn/gemini-nano-banana-mcp>

## 下一步

1. 验证 `count: 2` 的真实多张调用
2. 决定是否给 8083 加 systemd --user / WSL 自启（现在重启后要手动拉起）
3. 考虑把 `~/opt/gemini-web2api` 的旧 DB 归档
