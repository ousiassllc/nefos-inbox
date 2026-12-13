#!/usr/bin/env bash
# macOS の .app に署名する（build/darwin/Taskfile.yml の create:app:bundle から呼ぶ）。
# 使い方: sign.sh <.app のパス> <Contents/MacOS の主の実行ファイル名>
# 環境変数 MACOS_SIGN_IDENTITY（Developer ID Application の証明書の名前かハッシュ）が
#   - あるとき: Developer ID で署名する（--options runtime --timestamp。--deep は使わず、内側の実行物から順に署名する）。
#               MACOS_KEYCHAIN があれば、そのキーチェーンだけから証明書を探す（CI の一時キーチェーン）
#   - 無いとき: ad-hoc 署名（ローカル開発用。arm64 のバイナリは署名が無いと起動しない。開発元の署名・公証ではない）
# 証明書・鍵はこのスクリプトでは扱わない（キーチェーンに入っている前提）。
set +x
# macOS 標準の bash 3.2 でも動くよう、空の配列は ${arr[@]+"${arr[@]}"} で展開する
set -euo pipefail

app="${1:?.app のパスを渡す}"
main="${2:?主の実行ファイル名を渡す}"
identity="${MACOS_SIGN_IDENTITY:-}"

if [ -z "$identity" ]; then
  codesign --force --deep --sign - "$app"
  exit 0
fi

keychain_args=()
[ -z "${MACOS_KEYCHAIN:-}" ] || keychain_args=(--keychain "$MACOS_KEYCHAIN")

sign_developer_id() {
  codesign --force --options runtime --timestamp --sign "$identity" ${keychain_args[@]+"${keychain_args[@]}"} "$@"
}

# 入れ子のコード（フレームワーク・dylib・ヘルパーの .app・XPC・プラグイン）を、深いものから先に署名する
while IFS= read -r nested; do
  sign_developer_id "$nested"
done < <(
  find "$app/Contents" \( -name '*.framework' -o -name '*.dylib' -o -name '*.app' -o -name '*.xpc' -o -name '*.appex' \) -print \
    | awk '{ n = gsub("/", "/"); print n "\t" $0 }' | sort -rn | cut -f2-
)
# Contents/MacOS の主の実行ファイル以外（あれば）。主の実行ファイルは .app の署名に含まれる
while IFS= read -r exe; do
  sign_developer_id "$exe"
done < <(find "$app/Contents/MacOS" -type f ! -name "$main" | sort)
sign_developer_id "$app"
