#!/usr/bin/env bash
# macOS の署名・公証の秘密を、ジョブの間だけ一時キーチェーンと一時ファイルに置く（release.yml の macos ジョブ）。
# 使い方: macos-keychain.sh setup | teardown   （teardown は if: always() で必ず呼ぶ。何度呼んでもよい）
# setup の環境変数: MACOS_CERTIFICATE_P12_BASE64・MACOS_CERTIFICATE_PASSWORD・APPLE_API_KEY_P8_BASE64・APPLE_API_KEY_ID・APPLE_TEAM_ID・RUNNER_TEMP・GITHUB_ENV
# setup は次の 3 つだけを GITHUB_ENV に書く（どれも秘密ではない。パスと証明書のハッシュ）:
#   MACOS_KEYCHAIN（一時キーチェーンのパス）・MACOS_SIGN_IDENTITY（Developer ID Application の証明書の SHA-1）・APPLE_API_KEY_PATH（.p8 の一時ファイル）
# Developer ID の中間証明書（Apple の公式 URL から取得）を一時キーチェーンに入れ、一時キーチェーンを検索リスト（user ドメイン）の末尾に足す。
# 証明書の鎖が組めないと、find-identity -v が Developer ID Application を有効と判定しないため。
# 共用の Mac のため、検索リストは元の内容を $RUNNER_TEMP に控え、teardown（失敗時も）で必ず元へ戻す。既定のキーチェーンは変えない（codesign には --keychain で渡す）。
set +x
set -Eeuo pipefail

mode="${1:?setup か teardown を渡す}"
: "${RUNNER_TEMP:?RUNNER_TEMP が無い}"
keychain="$RUNNER_TEMP/nefos-sign.keychain-db"
p12="$RUNNER_TEMP/nefos-sign.p12"
p8="$RUNNER_TEMP/nefos-apple-api-key.p8"
# 一時キーチェーンを足す前の検索リスト（パスだけ。秘密ではない）。teardown が戻すのに使う
list_file="$RUNNER_TEMP/nefos-sign.keychain-list"
# 中間証明書と、失敗時の診断用に分けた証明書の置き場（どれも公開の証明書）
work_dir="$RUNNER_TEMP/nefos-sign.certs"

# Apple の公式の Developer ID の中間証明書（Developer ID Certification Authority・Developer ID G2）
intermediate_urls=(
  "https://www.apple.com/certificateauthority/DeveloperIDCA.cer"
  "https://www.apple.com/certificateauthority/DeveloperIDG2CA.cer"
)

# 検索リストを、setup の前の内容へ戻す（控えが無ければ何もしない。何度呼んでもよい）
restore_search_list() {
  [ -f "$list_file" ] || return 0
  local orig=() line
  while IFS= read -r line; do
    if [ -n "$line" ]; then orig+=("$line"); fi
  done < "$list_file"
  if [ "${#orig[@]}" -gt 0 ]; then
    security list-keychains -d user -s "${orig[@]}" >/dev/null 2>&1 || true
  fi
  rm -f -- "$list_file"
}

# 戻すのが先（キーチェーンを消す前に、リストから外す）
teardown() {
  restore_search_list
  security delete-keychain "$keychain" >/dev/null 2>&1 || true
  rm -rf -- "$keychain" "$p12" "$p8" "$work_dir"
}

fail() {
  echo "$1" >&2
  teardown
  exit 1
}

# Apple の公式 URL から中間証明書を取り、sha256 を出して一時キーチェーンに入れる。取れない・証明書でないときは止める
import_intermediates() {
  local url file sha
  mkdir -p "$work_dir"
  for url in "${intermediate_urls[@]}"; do
    file="$work_dir/${url##*/}"
    if ! curl -fsSL --retry 3 --retry-delay 2 --connect-timeout 20 --max-time 120 -o "$file" "$url"; then
      fail "Developer ID の中間証明書を取れない: $url"
    fi
    openssl x509 -inform DER -in "$file" -noout >/dev/null 2>&1 || fail "取ったファイルが証明書（DER）ではない: $url"
    sha="$(shasum -a 256 "$file" | awk '{ print $1 }')"
    echo "中間証明書 ${url##*/} sha256=$sha ($url)"
    security import "$file" -k "$keychain" >/dev/null
  done
}

# 一時キーチェーンを、検索リスト（user ドメイン）の末尾に足す。元のリストは先に控える
add_to_search_list() {
  local orig=() line
  while IFS= read -r line; do
    line="${line#"${line%%[![:space:]]*}"}"
    line="${line%"${line##*[![:space:]]}"}"
    line="${line#\"}"
    line="${line%\"}"
    if [ -n "$line" ]; then orig+=("$line"); fi
  done < <(security list-keychains -d user)
  : > "$list_file"
  if [ "${#orig[@]}" -gt 0 ]; then
    printf '%s\n' "${orig[@]}" > "$list_file"
    security list-keychains -d user -s "${orig[@]}" "$keychain" >/dev/null
  else
    security list-keychains -d user -s "$keychain" >/dev/null
  fi
}

# 署名に使う Developer ID Application の証明書（APPLE_TEAM_ID のもの）の SHA-1。無ければ空
find_signing_identity() {
  security find-identity -v -p codesigning "$keychain" \
    | awk -v team="($APPLE_TEAM_ID)" '/Developer ID Application/ && index($0, team) && !seen++ { print $2 }'
}

# 見つからないときの診断。証明書・秘密鍵の中身は出さない（名前・発行者・Team ID だけ）
print_diagnostics() {
  echo "--- security find-identity -p codesigning（-v なし。無効な証明書も出る）" >&2
  security find-identity -p codesigning "$keychain" >&2 || true
  echo "--- 一時キーチェーンの証明書（名前・Team ID・発行者だけ）" >&2
  mkdir -p "$work_dir/diag"
  security find-certificate -a -p "$keychain" 2>/dev/null \
    | awk -v d="$work_dir/diag" '/-----BEGIN CERTIFICATE-----/ { n++; f = sprintf("%s/c%d.pem", d, n) } f { print > f } /-----END CERTIFICATE-----/ { close(f); f = "" }' || true
  local pem
  for pem in "$work_dir"/diag/c*.pem; do
    [ -f "$pem" ] || continue
    openssl x509 -in "$pem" -noout -subject -issuer -nameopt multiline 2>/dev/null \
      | awk '
          /^subject=/ { sec = "subject"; next }
          /^issuer=/ { sec = "issuer"; next }
          /^[[:space:]]*commonName[[:space:]]*=/ { sub(/^[^=]*=[[:space:]]*/, ""); cn[sec] = $0; next }
          /^[[:space:]]*organizationalUnitName[[:space:]]*=/ { sub(/^[^=]*=[[:space:]]*/, ""); ou[sec] = $0; next }
          END { printf "  名前: %s / Team ID: %s / 発行者: %s\n", cn["subject"], ou["subject"], cn["issuer"] }' >&2 || true
  done
  rm -rf -- "$work_dir/diag"
}

case "$mode" in
  teardown)
    teardown
    ;;
  setup)
    : "${GITHUB_ENV:?GITHUB_ENV が無い}"
    : "${MACOS_CERTIFICATE_P12_BASE64:?MACOS_CERTIFICATE_P12_BASE64 が無い}"
    : "${MACOS_CERTIFICATE_PASSWORD:?MACOS_CERTIFICATE_PASSWORD が無い}"
    : "${APPLE_API_KEY_P8_BASE64:?APPLE_API_KEY_P8_BASE64 が無い}"
    : "${APPLE_TEAM_ID:?APPLE_TEAM_ID が無い}"
    # 前の実行の残りがあれば消してから作る。途中で失敗しても秘密のファイルとキーチェーンを残さない
    teardown
    trap teardown ERR
    umask 077

    # このキーチェーンの鍵はこのジョブの間だけ使う（使い捨てのランダムなパスワード）
    kc_password="$(openssl rand -hex 24)"
    security create-keychain -p "$kc_password" "$keychain"
    security set-keychain-settings -lut 21600 "$keychain"
    security unlock-keychain -p "$kc_password" "$keychain"

    printf '%s' "$MACOS_CERTIFICATE_P12_BASE64" | tr -d '[:space:]' | openssl base64 -d -A > "$p12"
    # security import は p12 のパスワードを -P の引数でしか受け取れない（標準入力・環境変数の手段が無い）
    security import "$p12" -k "$keychain" -f pkcs12 -P "$MACOS_CERTIFICATE_PASSWORD" -T /usr/bin/codesign -T /usr/bin/security
    rm -f -- "$p12"
    # codesign が、パスワードの確認のダイアログ無しで鍵を使えるようにする
    security set-key-partition-list -S apple-tool:,apple:,codesign: -s -k "$kc_password" "$keychain" >/dev/null

    # 中間証明書を入れて、一時キーチェーンを検索リストに足す。これで Developer ID Application の鎖が組める
    import_intermediates
    add_to_search_list

    # find-identity -v が非 0 で終わっても、診断を出してから失敗する（ここで止まらない）
    identity="$(find_signing_identity)" || identity=""
    if [ -z "$identity" ]; then
      print_diagnostics
      fail "一時キーチェーンに、Team ID $APPLE_TEAM_ID の Developer ID Application の証明書が無い（MACOS_CERTIFICATE_P12_BASE64 を確かめる）"
    fi

    printf '%s' "$APPLE_API_KEY_P8_BASE64" | tr -d '[:space:]' | openssl base64 -d -A > "$p8"
    {
      echo "MACOS_KEYCHAIN=$keychain"
      echo "MACOS_SIGN_IDENTITY=$identity"
      echo "APPLE_API_KEY_PATH=$p8"
    } >> "$GITHUB_ENV"
    echo "署名の準備ができた（一時キーチェーン・証明書 $identity）"
    ;;
  *)
    echo "setup か teardown を渡す: $mode" >&2
    exit 2
    ;;
esac
