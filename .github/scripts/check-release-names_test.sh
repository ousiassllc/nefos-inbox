#!/usr/bin/env bash
# check-release-names.sh のテスト。実行: bash .github/scripts/check-release-names_test.sh
set -euo pipefail

script="$(cd "$(dirname "$0")" && pwd)/check-release-names.sh"
fail=0
ok() { echo "ok   $1"; }
ng() { echo "FAIL $1"; fail=1; }

update_names=(UPDATE_SIGNING_KEY UPDATE_SIGNING_KID R2_CI_ACCESS_KEY_ID R2_CI_SECRET_ACCESS_KEY CF_ACCESS_CLIENT_ID CF_ACCESS_CLIENT_SECRET ADMIN_API_TOKEN LICENSE_BASE_URL R2_ACCOUNT_ID R2_BUCKET)
release_names=(MACOS_CERTIFICATE_P12_BASE64 MACOS_CERTIFICATE_PASSWORD APPLE_API_KEY_P8_BASE64 APPLE_API_KEY_ID APPLE_API_ISSUER_ID APPLE_TEAM_ID)

# run <環境の種類> <値を入れる名前…>: 名前ごとに「secret-<名前>」という値を入れて動かす。標準出力+標準エラーを $out に、終了コードを $code に
run() {
  local kind="$1" name
  shift
  local -a envs=()
  for name in "$@"; do
    case "$name" in
      LICENSE_BASE_URL) envs+=("$name=https://license-staging.example.test") ;;
      R2_ACCOUNT_ID) envs+=("$name=acct123") ;;
      R2_BUCKET) envs+=("$name=bucket-x") ;;
      *) envs+=("$name=secret-$name") ;;
    esac
  done
  code=0
  out="$(env -i PATH="$PATH" "${envs[@]}" bash "$script" "$kind" 2>&1)" || code=$?
}

run staging "${update_names[@]}"
if [ "$code" = 0 ]; then ok "staging の名前がそろえば成功"; else ng "staging の名前がそろっているのに失敗: $out"; fi
run production "${update_names[@]}"
if [ "$code" = 0 ]; then ok "production の名前がそろえば成功"; else ng "production: $out"; fi
run release "${release_names[@]}"
if [ "$code" = 0 ]; then ok "release の名前がそろえば成功"; else ng "release: $out"; fi

# 足りない名前を全部並べて失敗する（値は出さない）
run staging UPDATE_SIGNING_KEY UPDATE_SIGNING_KID R2_CI_ACCESS_KEY_ID CF_ACCESS_CLIENT_ID CF_ACCESS_CLIENT_SECRET LICENSE_BASE_URL
if [ "$code" != 0 ] && grep -q 'R2_CI_SECRET_ACCESS_KEY（Secret）' <<<"$out" && grep -q 'ADMIN_API_TOKEN（Secret）' <<<"$out" \
  && grep -q 'R2_ACCOUNT_ID（Variable）' <<<"$out" && grep -q 'R2_BUCKET（Variable）' <<<"$out"; then
  ok "足りない名前を全部並べて失敗する"
else ng "足りない名前の報告が不足: code=$code $out"; fi
if grep -q 'secret-' <<<"$out"; then ng "値がログに出ている"; else ok "値は出さない"; fi
if grep -q 'UPDATE_SIGNING_KEY（' <<<"$out"; then ng "ある名前を足りないと報告した"; else ok "ある名前は報告しない"; fi

run release MACOS_CERTIFICATE_P12_BASE64 APPLE_API_KEY_ID
if [ "$code" != 0 ] && grep -q 'APPLE_TEAM_ID（Variable）' <<<"$out" && grep -q 'APPLE_API_KEY_P8_BASE64（Secret）' <<<"$out"; then ok "release の足りない名前"; else ng "release の足りない名前: $out"; fi

# staging の名前しか無い環境に production を求めると、release の名前は要らない（環境ごとに別の一覧）
run production "${release_names[@]}"
if [ "$code" != 0 ] && grep -q 'UPDATE_SIGNING_KEY' <<<"$out"; then ok "環境ごとに一覧が違う"; else ng "環境ごとの一覧: $out"; fi

# Variable の形（register-release.sh・r2-put.sh と同じ式）。形が悪ければ名前を出して失敗し、値は出さない
for bad in "LICENSE_BASE_URL=http://insecure.example.test" "LICENSE_BASE_URL=https://license.example.test/path" "R2_ACCOUNT_ID=acct_123" "R2_BUCKET=bucket/x"; do
  name="${bad%%=*}"
  code=0
  out="$(env -i PATH="$PATH" "${update_names[@]/%/=secret-x}" LICENSE_BASE_URL=https://license.example.test R2_ACCOUNT_ID=acct123 R2_BUCKET=bucket-x "$bad" bash "$script" production 2>&1)" || code=$?
  value="${bad#*=}"
  if [ "$code" != 0 ] && grep -q "$name（Variable。形が正しくない）" <<<"$out" && ! grep -qF "$value" <<<"$out"; then ok "形の悪い $name は失敗し、値を出さない"; else ng "形の検査 $bad: code=$code $out"; fi
done

# 空白だけの値は無いのと同じ
code=0
out="$(env -i PATH="$PATH" "${update_names[@]/%/=x}" ADMIN_API_TOKEN="  " bash "$script" staging 2>&1)" || code=$?
if [ "$code" != 0 ] && grep -q 'ADMIN_API_TOKEN（Secret）' <<<"$out"; then ok "空白だけの値は足りない扱い"; else ng "空白だけの値: code=$code $out"; fi

code=0
bash "$script" bogus >/dev/null 2>&1 || code=$?
if [ "$code" = 2 ]; then ok "知らない環境は 2 で失敗"; else ng "知らない環境の終了コード: $code"; fi

exit "$fail"
