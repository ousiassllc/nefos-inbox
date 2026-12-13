#!/usr/bin/env bash
# sign-update-file.sh のテスト。実行: bash .github/scripts/sign-update-file_test.sh
# 鍵はテストの中で作る使い捨て。署名は openssl で検証して、ousiass-license の「更新ファイルの署名」の形式と一致することを確かめる。
set -euo pipefail

script="$(cd "$(dirname "$0")" && pwd)/sign-update-file.sh"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
cd "$work"
fail=0
ok() { echo "ok   $1"; }
ng() { echo "FAIL $1"; fail=1; }

openssl genpkey -algorithm ed25519 -out key.pem 2>/dev/null
openssl pkey -in key.pem -pubout -out pub.pem 2>/dev/null
printf 'installer-bytes\n' > nefos-inbox-1.2.3-windows-amd64-installer.exe
file=nefos-inbox-1.2.3-windows-amd64-installer.exe
sha="$(sha256sum "$file" | cut -d' ' -f1)"

sign() { UPDATE_SIGNING_KEY="$(cat key.pem)" UPDATE_SIGNING_KID=upd-nefos-inbox-2026-1 bash "$script" "$@"; }

json="$(sign nefos-inbox 1.2.3 windows amd64 "$file" 2>err.txt)"
want_keys='["arch","filename","kid","os","r2_key","sha256","signature","size"]'
if [ "$(jq -c 'keys' <<<"$json")" = "$want_keys" ]; then ok "artifacts の要素の項目がそろう"; else ng "項目: $json"; fi
if [ "$(jq -r .r2_key <<<"$json")" = "nefos-inbox/1.2.3/windows-amd64/$file" ] \
  && [ "$(jq -r .filename <<<"$json")" = "$file" ] && [ "$(jq -r .kid <<<"$json")" = upd-nefos-inbox-2026-1 ] \
  && [ "$(jq -r .sha256 <<<"$json")" = "$sha" ] && [ "$(jq .size <<<"$json")" = "$(wc -c < "$file" | tr -d ' ')" ]; then
  ok "r2_key・filename・kid・sha256・size"
else ng "値: $json"; fi

# signature は base64url（パディングなし）で、openssl が公開鍵で検証できる（署名対象は 6 行・末尾の改行なし）
sig="$(jq -r .signature <<<"$json")"
if [[ "$sig" =~ ^[A-Za-z0-9_-]{86}$ ]]; then ok "signature は 64 バイトの base64url（パディングなし）"; else ng "signature の形: $sig"; fi
b64="$(tr '_-' '/+' <<<"$sig")=="
base64 -d <<<"$b64" > sig.bin
printf 'ousiass-update/v1\nnefos-inbox\n1.2.3\nwindows\namd64\n%s' "$sha" > message
if openssl pkeyutl -verify -pubin -inkey pub.pem -rawin -in message -sigfile sig.bin >/dev/null 2>&1; then
  ok "openssl で署名を検証できる"
else ng "署名が検証できない"; fi

# 検証が意味を持つこと（対象が 1 つでも違えば通らない）
for variant in 'ousiass-update/v1\nnefos-inbox\n1.2.4\nwindows\namd64\n%s' 'ousiass-update/v1\nnefos-inbox\n1.2.3\ndarwin\namd64\n%s' \
  'ousiass-update/v1\nnefos-inbox\n1.2.3\nwindows\namd64\n%s\n' 'ousiass-update/v1\nother\n1.2.3\nwindows\namd64\n%s'; do
  # shellcheck disable=SC2059
  printf "$variant" "$sha" > other
  if openssl pkeyutl -verify -pubin -inkey pub.pem -rawin -in other -sigfile sig.bin >/dev/null 2>&1; then ng "違う署名対象が通った: $variant"; else ok "違う署名対象は通らない"; fi
done

# 秘密鍵が出力に出ない・ファイルに残らない
if grep -q 'PRIVATE KEY' <<<"$json" || grep -q 'PRIVATE KEY' err.txt; then ng "秘密鍵が出力に出た"; else ok "秘密鍵は出力に出ない"; fi

# 入力の検査
fails() { # 名前 コマンド…
  local name="$1"
  shift
  if "$@" >/dev/null 2>&1; then ng "$name: 失敗するはずが成功した"; else ok "$name"; fi
}
fails "version に v を付けると失敗" sign nefos-inbox v1.2.3 windows amd64 "$file"
fails "nightly の版は署名しない" sign nefos-inbox 1.2.3-nightly.20261213 windows amd64 "$file"
fails "知らない os は失敗" sign nefos-inbox 1.2.3 plan9 amd64 "$file"
fails "ファイルが無ければ失敗" sign nefos-inbox 1.2.3 windows amd64 missing.exe
openssl genpkey -algorithm EC -pkeyopt ec_paramgen_curve:P-256 -out ec.pem 2>/dev/null
fails "Ed25519 でない鍵は失敗" env UPDATE_SIGNING_KEY="$(cat ec.pem)" UPDATE_SIGNING_KID=k bash "$script" nefos-inbox 1.2.3 windows amd64 "$file"
fails "鍵が空なら失敗" env UPDATE_SIGNING_KEY="" UPDATE_SIGNING_KID=k bash "$script" nefos-inbox 1.2.3 windows amd64 "$file"

exit "$fail"
