# shellcheck shell=bash
# curl に渡す秘密を、コマンドライン（ps に見える）に載せないための補助。source して使う。
# curl_cfg <オプション名> <値> の出力を `curl -K -`（標準入力から設定を読む）へパイプで渡す。
#   { curl_cfg user "$ID:$SECRET"; curl_cfg header "Authorization: Bearer $TOKEN"; } | curl -K - …
# printf はシェルの組み込みで、別のプロセスの引数にならない。値の \ と " は設定ファイルの形式に合わせてエスケープする。
curl_cfg() {
  local value="$2"
  case "$value" in
    *$'\n'* | *$'\r'*)
      echo "curl の設定値に改行は使えない: $1" >&2
      return 1
      ;;
  esac
  value="${value//\\/\\\\}"
  value="${value//\"/\\\"}"
  printf '%s = "%s"\n' "$1" "$value"
}
