#!/usr/bin/env bash
# r2-put.sh のテスト。実行: bash .github/scripts/r2-put_test.sh
# curl は PATH の先頭の偽物（fake-curl.sh）に差し替え、渡された引数・設定を確かめる（ネットワークには出ない）。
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
printf 'payload' > file.zip

export PATH="$work/bin:$PATH"
export R2_ACCOUNT_ID=acct123 R2_BUCKET=bucket-x R2_CI_ACCESS_KEY_ID=AKIDTEST R2_CI_SECRET_ACCESS_KEY=SECRETTEST
key=nefos-inbox/1.2.3/darwin-arm64/nefos-inbox-1.2.3-darwin-arm64.zip

# run <HEAD,PUT の状態> : $log に記録の置き場、$out に出力、$code に終了コード
run() {
  log="$(mktemp -d "$work/log.XXXX")"
  code=0
  out="$(FAKE_CURL_DIR="$log" FAKE_CURL_STATUS="$1" bash "$dir/r2-put.sh" file.zip "$key" 2>&1)" || code=$?
}
calls() { find "$log" -name '*.args' | wc -l | tr -d ' '; }

run "404 200"
if [ "$code" = 0 ] && [ "$(calls)" = 2 ]; then ok "HEAD が 404 なら PUT して成功"; else ng "成功の経路: code=$code calls=$(calls) $out"; fi
url="https://acct123.r2.cloudflarestorage.com/bucket-x/$key"
if grep -qxF -- "$url" "$log/1.args" && grep -qxF -- "$url" "$log/2.args"; then ok "エンドポイントとキー"; else ng "URL: $(cat "$log/1.args")"; fi
if grep -qx -- '-I' "$log/1.args" && ! grep -qx -- '-I' "$log/2.args"; then ok "1 回目は HEAD、2 回目は PUT"; else ng "HEAD/PUT の区別"; fi
if grep -qxF -- 'aws:amz:auto:s3' "$log/1.args" && grep -qxF -- '--aws-sigv4' "$log/2.args"; then ok "--aws-sigv4 aws:amz:auto:s3"; else ng "sigv4"; fi
if grep -qx -- '-T' "$log/2.args" && grep -qx -- 'file.zip' "$log/2.args"; then ok "PUT はファイルを -T で送る"; else ng "-T"; fi
if grep -qF 'x-amz-content-sha256: UNSIGNED-PAYLOAD' "$log/1.stdin" && grep -qF 'x-amz-content-sha256: UNSIGNED-PAYLOAD' "$log/2.stdin"; then
  ok "x-amz-content-sha256: UNSIGNED-PAYLOAD"
else ng "UNSIGNED-PAYLOAD"; fi
if grep -qF 'user = "AKIDTEST:SECRETTEST"' "$log/1.stdin"; then ok "アクセスキーは標準入力の設定で渡す"; else ng "user の設定"; fi
if grep -rqE 'AKIDTEST|SECRETTEST' "$log"/*.args || grep -qE 'AKIDTEST|SECRETTEST' <<<"$out"; then ng "秘密がコマンドラインかログに出た"; else ok "秘密はコマンドラインにもログにも出ない"; fi

run "200"
if [ "$code" != 0 ] && [ "$(calls)" = 1 ] && grep -q '既にある' <<<"$out"; then ok "HEAD が 200（既にある）なら置かずに失敗"; else ng "既存: code=$code calls=$(calls) $out"; fi
run "403"
if [ "$code" != 0 ] && [ "$(calls)" = 1 ]; then ok "HEAD が 404 でも 200 でもなければ失敗"; else ng "HEAD 403: code=$code"; fi
run "404 500"
if [ "$code" != 0 ] && grep -q 'PUT が失敗' <<<"$out"; then ok "PUT が 200 でなければ失敗"; else ng "PUT 500: code=$code $out"; fi

code=0
FAKE_CURL_DIR="$(mktemp -d "$work/log.XXXX")" bash "$dir/r2-put.sh" file.zip '../etc/passwd' >/dev/null 2>&1 || code=$?
if [ "$code" != 0 ]; then ok "キーの形が違えば失敗"; else ng "不正なキーを受けた"; fi
code=0
R2_CI_SECRET_ACCESS_KEY="" FAKE_CURL_DIR="$(mktemp -d "$work/log.XXXX")" bash "$dir/r2-put.sh" file.zip "$key" >/dev/null 2>&1 || code=$?
if [ "$code" != 0 ]; then ok "環境変数が空なら失敗"; else ng "空の秘密を受けた"; fi

exit "$fail"
