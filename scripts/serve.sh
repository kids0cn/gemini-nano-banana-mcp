#!/usr/bin/env bash
# 启动 gemini-web2api-plus。参数与密钥都放在仓库外：
#   ${GEMINI_WEB2API_ENV:-~/.config/gemini-web2api/env}   (600 权限)
# 被 systemd --user 调用，也可以手动跑；仓库里不含任何凭证。
set -euo pipefail

ENV_FILE="${GEMINI_WEB2API_ENV:-$HOME/.config/gemini-web2api/env}"
if [ ! -r "$ENV_FILE" ]; then
  echo "缺少 $ENV_FILE（需要 PORT / ADMIN_TOKEN / API_KEY，可选 PROXY / HTTPS_PROXY）" >&2
  exit 1
fi
# shellcheck disable=SC1090
source "$ENV_FILE"

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

: "${ADMIN_TOKEN:?ADMIN_TOKEN 未设置}"
: "${API_KEY:?API_KEY 未设置}"

export HTTPS_PROXY="${HTTPS_PROXY:-}" HTTP_PROXY="${HTTP_PROXY:-}"
export NO_PROXY="${NO_PROXY:-localhost,127.0.0.1}" no_proxy="${no_proxy:-localhost,127.0.0.1}"

args=(--port "${PORT:-8083}" --db "$ROOT/data/gemini.db"
      --admin-token "$ADMIN_TOKEN" --api-key "$API_KEY")
if [ -n "${PROXY:-}" ]; then
  args+=(--proxy "$PROXY")
fi

exec "$ROOT/gemini-web2api-plus" "${args[@]}"
