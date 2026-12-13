#!/usr/bin/env bash
# 更新用の成果物に署名し、ousiass-license の POST /admin/v1/releases の artifacts の 1 要素（JSON）を標準出力に出す。
# 使い方: sign-update-file.sh <product> <version X.Y.Z（v なし）> <os> <arch> <ファイル>
# 環境変数: UPDATE_SIGNING_KEY（Ed25519 の秘密鍵。PKCS#8 の PEM）・UPDATE_SIGNING_KID
# 署名の形式は ousiass-license の docs/api/endpoints.md「更新ファイルの署名」:
#   署名対象 = 次の 6 行を \n で区切り、末尾に改行を付けない
#     ousiass-update/v1 / <product> / <version> / <os> / <arch> / <sha256（16 進・小文字）>
#   signature = 署名（64 バイト）の base64url（パディングなし）
# R2 のキーは <product>/<version>/<os>-<arch>/<filename>。秘密鍵はファイルにも標準出力にも書かない。
set +x
set -euo pipefail

product="${1:?product を渡す}"
version="${2:?version を渡す}"
os="${3:?os を渡す}"
arch="${4:?arch を渡す}"
file="${5:?ファイルを渡す}"
: "${UPDATE_SIGNING_KEY:?UPDATE_SIGNING_KEY が無い}"
: "${UPDATE_SIGNING_KID:?UPDATE_SIGNING_KID が無い}"

[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "version は v を除いた X.Y.Z で渡す: $version" >&2; exit 2; }
[[ "$os" =~ ^(windows|darwin|linux)$ ]] || { echo "os が正しくない: $os" >&2; exit 2; }
[[ "$arch" =~ ^(amd64|arm64)$ ]] || { echo "arch が正しくない: $arch" >&2; exit 2; }
[[ "$UPDATE_SIGNING_KID" =~ ^[A-Za-z0-9._-]+$ ]] || { echo "UPDATE_SIGNING_KID の形が正しくない" >&2; exit 2; }
filename="$(basename "$file")"
[[ "$filename" =~ ^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$ ]] || { echo "ファイル名の形が正しくない（128 文字までの [A-Za-z0-9._-]）: $filename" >&2; exit 2; }
[ -f "$file" ] || { echo "ファイルが無い: $file" >&2; exit 2; }
if ! openssl version | grep -q '^OpenSSL 3'; then
  echo "OpenSSL 3 が要る（pkeyutl -rawin）: $(openssl version)" >&2
  exit 2
fi

sha256="$(sha256sum "$file" | cut -d' ' -f1)"
size="$(wc -c < "$file" | tr -d '[:space:]')"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
printf 'ousiass-update/v1\n%s\n%s\n%s\n%s\n%s' "$product" "$version" "$os" "$arch" "$sha256" > "$tmp/message"

# 秘密鍵はプロセス置換（パイプ）で openssl に渡し、ファイルに残さない
openssl pkeyutl -sign -rawin -inkey <(printf '%s\n' "$UPDATE_SIGNING_KEY") -in "$tmp/message" -out "$tmp/sig" 2>/dev/null \
  || { echo "署名に失敗した（UPDATE_SIGNING_KEY が Ed25519 の秘密鍵の PEM か確かめる）" >&2; exit 1; }
if [ "$(wc -c < "$tmp/sig" | tr -d '[:space:]')" != 64 ]; then
  echo "署名が 64 バイトでない（UPDATE_SIGNING_KEY が Ed25519 の鍵ではない）" >&2
  exit 1
fi
signature="$(base64 -w0 < "$tmp/sig" | tr '+/' '-_' | tr -d '=')"

jq -n \
  --arg os "$os" --arg arch "$arch" \
  --arg r2_key "$product/$version/$os-$arch/$filename" --arg filename "$filename" \
  --argjson size "$size" --arg sha256 "$sha256" \
  --arg signature "$signature" --arg kid "$UPDATE_SIGNING_KID" \
  '{os: $os, arch: $arch, r2_key: $r2_key, filename: $filename, size: $size, sha256: $sha256, signature: $signature, kid: $kid}'
