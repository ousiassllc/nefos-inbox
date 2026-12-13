#!/usr/bin/env bash
# ousiass-license にリリースを 1 回登録する（POST /admin/v1/releases）。登録した時点で公開される。
# 使い方: register-release.sh <product> <tag（vX.Y.Z）> <notes のファイル> <artifact の JSON（sign-update-file.sh の出力）>…
# 環境変数: LICENSE_BASE_URL・CF_ACCESS_CLIENT_ID・CF_ACCESS_CLIENT_SECRET・ADMIN_API_TOKEN
# 認証は Access のサービストークン（CF-Access-Client-Id / CF-Access-Client-Secret）と Authorization: Bearer。
# 秘密は curl の設定（-K -）として標準入力で渡し、コマンドラインにもログにも出さない。
# 201 以外は、応答の error.code をログに出して失敗する（応答の本文はそのまま出さない）。
set +x
set -euo pipefail
# shellcheck source=curl-config.sh source-path=SCRIPTDIR
source "$(dirname "${BASH_SOURCE[0]}")/curl-config.sh"

product="${1:?product を渡す}"
tag="${2:?tag を渡す}"
notes_file="${3:?notes のファイルを渡す}"
shift 3
[ "$#" -gt 0 ] || { echo "artifact の JSON を 1 つ以上渡す" >&2; exit 2; }
: "${LICENSE_BASE_URL:?LICENSE_BASE_URL が無い}"
: "${CF_ACCESS_CLIENT_ID:?CF_ACCESS_CLIENT_ID が無い}"
: "${CF_ACCESS_CLIENT_SECRET:?CF_ACCESS_CLIENT_SECRET が無い}"
: "${ADMIN_API_TOKEN:?ADMIN_API_TOKEN が無い}"

[[ "$tag" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "tag は vX.Y.Z で渡す: $tag" >&2; exit 2; }
[[ "$LICENSE_BASE_URL" =~ ^https://[A-Za-z0-9.-]+(:[0-9]+)?/?$ ]] || { echo "LICENSE_BASE_URL は https の URL（パス無し）で渡す" >&2; exit 2; }
[ -f "$notes_file" ] || { echo "notes のファイルが無い: $notes_file" >&2; exit 2; }
base="${LICENSE_BASE_URL%/}"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

# 本文は jq で組む（notes は 20,000 文字まで）
jq -s --arg product "$product" --arg tag "$tag" --rawfile notes "$notes_file" \
  '{product: $product, tag: $tag, notes: $notes[0:20000], artifacts: .}' "$@" > "$tmp/body.json"

code="$(
  {
    curl_cfg header "CF-Access-Client-Id: $CF_ACCESS_CLIENT_ID"
    curl_cfg header "CF-Access-Client-Secret: $CF_ACCESS_CLIENT_SECRET"
    curl_cfg header "Authorization: Bearer $ADMIN_API_TOKEN"
    curl_cfg header "Content-Type: application/json"
  } | curl -sS -K - --connect-timeout 30 --max-time 120 -X POST --data-binary "@$tmp/body.json" \
    -o "$tmp/response.json" -w '%{http_code}' "$base/admin/v1/releases"
)" || { echo "リリースの登録の通信に失敗した" >&2; exit 1; }

if [ "$code" = 201 ]; then
  echo "登録した: $(jq -c '{release_id, product, version, artifacts}' "$tmp/response.json" 2>/dev/null || echo "$tag")"
  exit 0
fi

# 失敗: 応答の error.code（と、足りない・余った OS・arch、R2 の対象）だけを出す
detail="$(jq -r '.error | select(type == "object") | [.code, (.missing // empty | tostring), (.unexpected // empty | tostring), (.artifact // empty | tostring)] | map(select(. != null and . != "")) | join(" ")' "$tmp/response.json" 2>/dev/null || true)"
echo "リリースの登録に失敗した: HTTP $code error.code=${detail:-（応答が JSON ではない）}" >&2
exit 1
