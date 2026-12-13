#!/usr/bin/env bash
# check-update-pubkey.sh のテスト。実行: bash .github/scripts/check-update-pubkey_test.sh
# 表は一時ファイル（internal/licensing/updatekeys.go と同じ書式）で確かめる。鍵はテストの中で作る使い捨て。
set -euo pipefail

script="$(cd "$(dirname "$0")" && pwd)/check-update-pubkey.sh"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
cd "$work"
fail=0
ok() { echo "ok   $1"; }
ng() { echo "FAIL $1"; fail=1; }

openssl genpkey -algorithm ed25519 -out key.pem 2>/dev/null
openssl genpkey -algorithm ed25519 -out other.pem 2>/dev/null
pubof() { openssl pkey -in "$1" -pubout -outform DER 2>/dev/null | tail -c 32 | base64 -w0; }
pub="$(pubof key.pem)"
other="$(pubof other.pem)"
kid=upd-nefos-inbox-2026-1

# check <表> [鍵] [kid] [環境]
check() { UPDATE_SIGNING_KEY="$(cat "${2:-key.pem}")" UPDATE_SIGNING_KID="${3:-$kid}" bash "$script" "${4:-}" "$1"; }
passes() { if check "$2" "${3:-key.pem}" "${4:-$kid}" "${5:-}" >/dev/null 2>&1; then ok "$1"; else ng "$1（成功のはずが失敗）"; fi; }
fails() { if check "$2" "${3:-key.pem}" "${4:-$kid}" "${5:-}" >/dev/null 2>err.txt; then ng "$1（失敗のはずが成功）"; else ok "$1"; fi; }

cat > table.go <<GO
package licensing

var stagingUpdateKeys = map[string]string{
	"$kid": "$pub",
}

var productionUpdateKeys = map[string]string{}
GO
passes "表に kid と公開鍵があれば成功" table.go

passes "staging の表にあれば staging で成功" table.go key.pem "$kid" staging
fails "staging の表にしか無い鍵は production では失敗" table.go key.pem "$kid" production

# 空の表（1 行の `{}`）の次の表の鍵を、空の表のものとして読まない
cat > emptyfirst.go <<GO
package licensing

// 例: "upd-nefos-inbox-2026-1": "xxxx",
var stagingUpdateKeys = map[string]string{}

var productionUpdateKeys = map[string]string{
	"$kid": "$pub",
}
GO
passes "production の表にある鍵は production で成功" emptyfirst.go key.pem "$kid" production
fails "staging の表が空なら、production の鍵があっても staging は失敗" emptyfirst.go key.pem "$kid" staging

cat > aligned.go <<GO
package licensing

var updateKeys = map[string]string{
	"upd-nefos-inbox-2025-1":  "$other",
	"$kid":     "$pub",
}
GO
passes "gofmt の整列（: のあとの空白が増えた行）でも読める" aligned.go

cat > empty.go <<'GO'
package licensing

var stagingUpdateKeys = map[string]string{}
var productionUpdateKeys = map[string]string{}
GO
fails "表が空なら失敗" empty.go
if grep -q "\"$kid\": \"$pub\"" err.txt; then ok "失敗の出力に、表へ入れる行（公開してよい値）を出す"; else ng "入れる行を出していない: $(cat err.txt)"; fi
if grep -q 'PRIVATE KEY' err.txt; then ng "秘密鍵が出力に出た"; else ok "秘密鍵は出力に出ない"; fi

cat > wrongpub.go <<GO
var m = map[string]string{
	"$kid": "$other",
}
GO
fails "kid は同じでも公開鍵が違えば失敗" wrongpub.go

cat > wrongkid.go <<GO
var m = map[string]string{
	"upd-nefos-inbox-2026-2": "$pub",
}
GO
fails "公開鍵は同じでも kid が違えば失敗" wrongkid.go

cat > commented.go <<GO
var m = map[string]string{
	// "$kid": "$pub",
}
GO
fails "コメントアウトした行は見ない" commented.go

fails "別の鍵の公開鍵は表に無ければ失敗" table.go other.pem
fails "表のファイルが無ければ失敗" missing.go
fails "知らない環境は失敗" table.go key.pem "$kid" bogus
openssl genpkey -algorithm EC -pkeyopt ec_paramgen_curve:P-256 -out ec.pem 2>/dev/null
fails "Ed25519 でない鍵は失敗" table.go ec.pem

exit "$fail"
