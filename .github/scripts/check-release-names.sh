#!/usr/bin/env bash
# 正式版のリリースに要る Secret・Variable が、その Environment に入っているかを名前だけで確かめる（release.yml の preflight）。
# 使い方: check-release-names.sh <staging|production|release>
# 値は環境変数で渡される（workflow の env に secrets.* と vars.* を並べる）。足りない名前を全部並べて exit 1 する。値は出さない。
# staging・production は LICENSE_BASE_URL・R2_ACCOUNT_ID・R2_BUCKET の形も確かめる（register-release.sh・r2-put.sh と同じ式。値は出さない）。
# release は macOS の署名・公証（Environment release）、staging・production は更新の署名・R2・登録。
set +x
set -euo pipefail

kind="${1:?staging・production・release のどれかを渡す}"
case "$kind" in
  staging | production)
    secrets=(UPDATE_SIGNING_KEY UPDATE_SIGNING_KID R2_CI_ACCESS_KEY_ID R2_CI_SECRET_ACCESS_KEY CF_ACCESS_CLIENT_ID CF_ACCESS_CLIENT_SECRET ADMIN_API_TOKEN)
    variables=(LICENSE_BASE_URL R2_ACCOUNT_ID R2_BUCKET)
    ;;
  release)
    secrets=(MACOS_CERTIFICATE_P12_BASE64 MACOS_CERTIFICATE_PASSWORD APPLE_API_KEY_P8_BASE64)
    variables=(APPLE_API_KEY_ID APPLE_API_ISSUER_ID APPLE_TEAM_ID)
    ;;
  *)
    echo "環境の種類が正しくない: $kind" >&2
    exit 2
    ;;
esac

missing=()
for name in "${secrets[@]}"; do
  # 空白だけの値も「無い」とみなす
  value="${!name:-}"
  [ -n "${value//[[:space:]]/}" ] || missing+=("${name}（Secret）")
done
for name in "${variables[@]}"; do
  value="${!name:-}"
  [ -n "${value//[[:space:]]/}" ] || missing+=("${name}（Variable）")
done

# Variable の形（値が入っているものだけ。上の確認で無いとされたものは重ねて報告しない）
bad_form() { # 名前 正規表現
  local value="${!1:-}"
  if [ -n "${value//[[:space:]]/}" ] && ! [[ "$value" =~ $2 ]]; then missing+=("$1（Variable。形が正しくない）"); fi
}
if [ "$kind" != release ]; then
  bad_form LICENSE_BASE_URL '^https://[A-Za-z0-9.-]+(:[0-9]+)?/?$'
  bad_form R2_ACCOUNT_ID '^[A-Za-z0-9-]+$'
  bad_form R2_BUCKET '^[A-Za-z0-9.-]+$'
fi

if [ "${#missing[@]}" -gt 0 ]; then
  echo "Environment $kind に、値の無い名前か形の正しくない値がある。設定してから出し直す（値はログに出さない）:" >&2
  printf '  - %s\n' "${missing[@]}" >&2
  exit 1
fi
echo "Environment $kind: 必要な名前はそろっている"
