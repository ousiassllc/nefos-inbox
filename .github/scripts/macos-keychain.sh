#!/usr/bin/env bash
# macOS の署名・公証の秘密を、ジョブの間だけ一時キーチェーンと一時ファイルに置く（release.yml の macos ジョブ）。
# 使い方: macos-keychain.sh setup | teardown   （teardown は if: always() で必ず呼ぶ。何度呼んでもよい）
# setup の環境変数: MACOS_CERTIFICATE_P12_BASE64・MACOS_CERTIFICATE_PASSWORD・APPLE_API_KEY_P8_BASE64・APPLE_API_KEY_ID・APPLE_TEAM_ID・RUNNER_TEMP・GITHUB_ENV
# setup は次の 3 つだけを GITHUB_ENV に書く（どれも秘密ではない。パスと証明書のハッシュ）:
#   MACOS_KEYCHAIN（一時キーチェーンのパス）・MACOS_SIGN_IDENTITY（Developer ID Application の証明書の SHA-1）・APPLE_API_KEY_PATH（.p8 の一時ファイル）
# 共用の Mac のため、キーチェーンの検索リスト・既定のキーチェーンは変えない（codesign には --keychain で渡す）。
set +x
set -euo pipefail

mode="${1:?setup か teardown を渡す}"
: "${RUNNER_TEMP:?RUNNER_TEMP が無い}"
keychain="$RUNNER_TEMP/nefos-sign.keychain-db"
p12="$RUNNER_TEMP/nefos-sign.p12"
p8="$RUNNER_TEMP/nefos-apple-api-key.p8"

teardown() {
  security delete-keychain "$keychain" >/dev/null 2>&1 || true
  rm -f -- "$keychain" "$p12" "$p8"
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

    # 署名に使う Developer ID Application の証明書（APPLE_TEAM_ID のもの）を選ぶ
    identity="$(security find-identity -v -p codesigning "$keychain" \
      | awk -v team="($APPLE_TEAM_ID)" '/Developer ID Application/ && index($0, team) { print $2; exit }')"
    if [ -z "$identity" ]; then
      echo "一時キーチェーンに、Team ID $APPLE_TEAM_ID の Developer ID Application の証明書が無い（MACOS_CERTIFICATE_P12_BASE64 を確かめる）" >&2
      exit 1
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
