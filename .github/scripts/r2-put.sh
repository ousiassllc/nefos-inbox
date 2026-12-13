#!/usr/bin/env bash
# 更新用の成果物を R2（S3 互換 API）に置く。同じキーが既にあれば置かずに失敗する（登録済みの版のファイルを再実行で上書きしないため）。
# 使い方: r2-put.sh <ファイル> <R2 のキー（<product>/<version>/<os>-<arch>/<filename>）>
# 環境変数: R2_ACCOUNT_ID・R2_BUCKET・R2_CI_ACCESS_KEY_ID・R2_CI_SECRET_ACCESS_KEY
# 署名は curl の --aws-sigv4（aws:amz:auto:s3）。本文は署名に含めない（x-amz-content-sha256: UNSIGNED-PAYLOAD）。
# アクセスキーは curl の設定（-K -）として標準入力で渡し、コマンドラインに載せない。
set +x
set -euo pipefail
# shellcheck source=curl-config.sh source-path=SCRIPTDIR
source "$(dirname "${BASH_SOURCE[0]}")/curl-config.sh"

file="${1:?ファイルを渡す}"
key="${2:?R2 のキーを渡す}"
: "${R2_ACCOUNT_ID:?R2_ACCOUNT_ID が無い}"
: "${R2_BUCKET:?R2_BUCKET が無い}"
: "${R2_CI_ACCESS_KEY_ID:?R2_CI_ACCESS_KEY_ID が無い}"
: "${R2_CI_SECRET_ACCESS_KEY:?R2_CI_SECRET_ACCESS_KEY が無い}"

[ -f "$file" ] || { echo "ファイルが無い: $file" >&2; exit 2; }
[[ "$R2_ACCOUNT_ID" =~ ^[A-Za-z0-9-]+$ ]] || { echo "R2_ACCOUNT_ID の形が正しくない" >&2; exit 2; }
[[ "$R2_BUCKET" =~ ^[A-Za-z0-9.-]+$ ]] || { echo "R2_BUCKET の形が正しくない" >&2; exit 2; }
[[ "$key" =~ ^[A-Za-z0-9._-]+(/[A-Za-z0-9._-]+)+$ ]] || { echo "R2 のキーの形が正しくない: $key" >&2; exit 2; }

url="https://${R2_ACCOUNT_ID}.r2.cloudflarestorage.com/${R2_BUCKET}/${key}"

# 認証の設定（秘密を含む）を curl の標準入力へ
cfg() {
  curl_cfg user "$R2_CI_ACCESS_KEY_ID:$R2_CI_SECRET_ACCESS_KEY"
  curl_cfg header "x-amz-content-sha256: UNSIGNED-PAYLOAD"
}

# 置く前に HEAD で確かめる。200 = 既にある（失敗）、404 = 無い（置く）、それ以外は失敗
code="$(cfg | curl -sS -K - --connect-timeout 30 --max-time 120 --aws-sigv4 "aws:amz:auto:s3" -I -o /dev/null -w '%{http_code}' "$url")" \
  || { echo "R2 への HEAD に失敗した: $key" >&2; exit 1; }
case "$code" in
  404) ;;
  200)
    echo "R2 に同じキーが既にある。上書きしない: $key（新しい版番号で出し直す）" >&2
    exit 1
    ;;
  *)
    echo "R2 への HEAD が想定外の状態: HTTP $code（$key）" >&2
    exit 1
    ;;
esac

code="$(cfg | curl -sS -K - --connect-timeout 30 --max-time 1800 --aws-sigv4 "aws:amz:auto:s3" -T "$file" -o /dev/null -w '%{http_code}' "$url")" \
  || { echo "R2 への PUT に失敗した: $key" >&2; exit 1; }
if [ "$code" != 200 ]; then
  echo "R2 への PUT が失敗した: HTTP $code（$key）" >&2
  exit 1
fi
echo "R2 に置いた: $key"
