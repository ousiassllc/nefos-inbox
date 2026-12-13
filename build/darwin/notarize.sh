#!/usr/bin/env bash
# .app を Apple の公証に出し、通ったらチケットを貼って（staple）検証する（build/darwin/Taskfile.yml の package から呼ぶ）。
# 使い方: notarize.sh <.app のパス>
# 公証に出すのは、.app を ditto で固めた一時の zip（公証サービスは .app そのものを受け付けない）。チケットは .app に貼る。
# 環境変数 MACOS_SIGN_IDENTITY が無いとき（ad-hoc 署名のローカル開発）は何もしない。あるときは公証が必須で、
# APPLE_API_KEY_PATH（App Store Connect の API キー .p8 のパス）・APPLE_API_KEY_ID・APPLE_API_ISSUER_ID が無ければ失敗する。
# .p8 の中身はこのスクリプトでは扱わない（パスだけ受け取る）。公証が通らなければ notarytool log を出して失敗する。
set +x
set -euo pipefail

app="${1:?.app のパスを渡す}"

if [ -z "${MACOS_SIGN_IDENTITY:-}" ]; then
  echo "MACOS_SIGN_IDENTITY が無い（ad-hoc 署名）ので公証しない"
  exit 0
fi
: "${APPLE_API_KEY_PATH:?APPLE_API_KEY_PATH が無い（公証に要る）}"
: "${APPLE_API_KEY_ID:?APPLE_API_KEY_ID が無い（公証に要る）}"
: "${APPLE_API_ISSUER_ID:?APPLE_API_ISSUER_ID が無い（公証に要る）}"
[ -f "$APPLE_API_KEY_PATH" ] || { echo "APPLE_API_KEY_PATH のファイルが無い" >&2; exit 1; }

auth=(--key "$APPLE_API_KEY_PATH" --key-id "$APPLE_API_KEY_ID" --issuer "$APPLE_API_ISSUER_ID")
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

ditto -c -k --keepParent "$app" "$tmp/notarize.zip"
# 公証の結果を待つ（--wait）。終了コードだけでなく、最後の status が Accepted かを見る
code=0
xcrun notarytool submit "$tmp/notarize.zip" "${auth[@]}" --wait --timeout 30m 2>&1 | tee "$tmp/submit.txt" || code=$?
id="$(awk '$1 == "id:" { print $2; exit }' "$tmp/submit.txt")"
status="$(awk '$1 == "status:" { s = $2 } END { print s }' "$tmp/submit.txt")"
if [ "$code" != 0 ] || [ "$status" != Accepted ]; then
  echo "公証が通らなかった（status=${status:-不明}, id=${id:-不明}）。notarytool log:" >&2
  if [ -n "$id" ]; then xcrun notarytool log "$id" "${auth[@]}" >&2 || true; fi
  exit 1
fi

# 公証が Accepted になった直後は、チケットがまだ取れず staple が失敗することがある。間を置いて数回やり直す
stapled=0
for i in 1 2 3 4 5; do
  if xcrun stapler staple "$app"; then stapled=1; break; fi
  echo "stapler staple に失敗した（$i/5）: $app" >&2
  sleep 15
done
[ "$stapled" = 1 ] || exit 1
xcrun stapler validate "$app"
spctl --assess --type execute --verbose=2 "$app"
echo "公証・staple・検証が済んだ: $app"
