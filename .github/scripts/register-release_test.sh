#!/usr/bin/env bash
# register-release.sh のテスト。実行: bash .github/scripts/register-release_test.sh
# curl は PATH の先頭の偽物（fake-curl.sh）に差し替え、送る本文・ヘッダー・ログを確かめる（ネットワークには出ない）。
set -euo pipefail

dir="$(cd "$(dirname "$0")" && pwd)"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
cd "$work"
mkdir bin
cp "$dir/fake-curl.sh" bin/curl
fail=0
ok() { echo "ok   $1"; }
ng() { echo "FAIL $1"; fail=1; }

export PATH="$work/bin:$PATH"
export LICENSE_BASE_URL=https://license-staging.example.test/ CF_ACCESS_CLIENT_ID=cfid-test CF_ACCESS_CLIENT_SECRET=cfsecret-test ADMIN_API_TOKEN=admintoken-test
secret_re='cfid-test|cfsecret-test|admintoken-test'

printf '## 変更点\n- テスト "引用" と \\ と 日本語\n' > notes.md
jq -n '{os:"windows",arch:"amd64",r2_key:"nefos-inbox/1.2.3/windows-amd64/a.exe",filename:"a.exe",size:3,sha256:"aa",signature:"sig1",kid:"upd-nefos-inbox-2026-1"}' > a.json
jq -n '{os:"darwin",arch:"arm64",r2_key:"nefos-inbox/1.2.3/darwin-arm64/b.zip",filename:"b.zip",size:4,sha256:"bb",signature:"sig2",kid:"upd-nefos-inbox-2026-1"}' > b.json

# run <状態> <応答の本文>
run() {
  log="$(mktemp -d "$work/log.XXXX")"
  code=0
  out="$(FAKE_CURL_DIR="$log" FAKE_CURL_STATUS="$1" FAKE_CURL_RESPONSE="$2" bash "$dir/register-release.sh" nefos-inbox v1.2.3 notes.md a.json b.json 2>&1)" || code=$?
}

run 201 '{"release_id":"r1","product":"nefos-inbox","version":"1.2.3","artifacts":2}'
if [ "$code" = 0 ] && grep -q 'r1' <<<"$out"; then ok "201 で成功する"; else ng "201: code=$code $out"; fi
if [ "$(find "$log" -name '*.args' | wc -l | tr -d ' ')" = 1 ]; then ok "登録の呼び出しは 1 回"; else ng "呼び出し回数"; fi
if grep -qxF -- 'https://license-staging.example.test/admin/v1/releases' "$log/1.args" && grep -qx -- 'POST' "$log/1.args"; then ok "POST /admin/v1/releases（末尾の / は除く）"; else ng "URL: $(cat "$log/1.args")"; fi
body="$log/1.body"
if jq -e '.product == "nefos-inbox" and .tag == "v1.2.3" and (.artifacts | length) == 2 and .artifacts[0].os == "windows" and .artifacts[1].os == "darwin"' "$body" >/dev/null; then
  ok "本文の product・tag・artifacts"
else ng "本文: $(cat "$body")"; fi
if [ "$(jq -r .notes "$body")" = "$(cat notes.md)" ]; then ok "notes は引用符・バックスラッシュ・日本語を保つ（jq で組む）"; else ng "notes: $(jq -r .notes "$body")"; fi
for h in 'CF-Access-Client-Id: cfid-test' 'CF-Access-Client-Secret: cfsecret-test' 'Authorization: Bearer admintoken-test' 'Content-Type: application/json'; do
  if grep -qF "header = \"$h\"" "$log/1.stdin"; then ok "ヘッダー: ${h%%:*}"; else ng "ヘッダー $h が無い"; fi
done
if grep -rqE "$secret_re" "$log"/*.args || grep -qE "$secret_re" <<<"$out"; then ng "秘密がコマンドラインかログに出た"; else ok "秘密はコマンドラインにもログにも出ない"; fi

run 409 '{"error":{"code":"release_exists","message":"x"}}'
if [ "$code" != 0 ] && grep -q 'HTTP 409' <<<"$out" && grep -q 'error.code=release_exists' <<<"$out"; then ok "409 は error.code を出して失敗"; else ng "409: code=$code $out"; fi
run 422 '{"error":{"code":"artifacts_incomplete","missing":["darwin/arm64"]}}'
if [ "$code" != 0 ] && grep -q 'artifacts_incomplete' <<<"$out" && grep -q 'darwin/arm64' <<<"$out"; then ok "422 は足りない OS・arch も出す"; else ng "422: $out"; fi
run 401 '<html>Access login for cfsecret-test</html>'
if [ "$code" != 0 ] && grep -q 'HTTP 401' <<<"$out" && ! grep -qE "$secret_re|html" <<<"$out"; then ok "JSON でない応答は本文を出さずに失敗"; else ng "401: $out"; fi
run 200 '{}'
if [ "$code" != 0 ]; then ok "201 以外は成功にしない"; else ng "200 を成功にした"; fi

code=0
LICENSE_BASE_URL=http://insecure.example.test FAKE_CURL_DIR="$(mktemp -d "$work/log.XXXX")" bash "$dir/register-release.sh" nefos-inbox v1.2.3 notes.md a.json >/dev/null 2>&1 || code=$?
if [ "$code" != 0 ]; then ok "http の URL は失敗"; else ng "http を受けた"; fi
code=0
FAKE_CURL_DIR="$(mktemp -d "$work/log.XXXX")" bash "$dir/register-release.sh" nefos-inbox 1.2.3-nightly.20261213 notes.md a.json >/dev/null 2>&1 || code=$?
if [ "$code" != 0 ]; then ok "正式版の形でない tag は登録しない"; else ng "nightly の tag を受けた"; fi

exit "$fail"
