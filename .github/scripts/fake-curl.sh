#!/usr/bin/env bash
# テスト用の偽の curl。PATH の先頭に `curl` という名前で置いて、スクリプトが curl に渡した内容を記録する（ネットワークには出ない）。
# 環境変数:
#   FAKE_CURL_DIR      記録の置き場（必須）。呼び出しごとに N.args（引数 1 行ずつ）・N.stdin（-K - で渡された設定）・N.body（--data-binary @ のファイルの写し）を書く
#   FAKE_CURL_STATUS   -w '%{http_code}' で返す値（既定 200）。呼び出し順に空白区切りで並べると 1 回目・2 回目… に使う（足りない分は最後の値）
#   FAKE_CURL_RESPONSE -o のファイルに書く応答の本文（既定は空）
set -euo pipefail
dir="${FAKE_CURL_DIR:?}"
n=$(($(find "$dir" -name '*.args' | wc -l) + 1))
printf '%s\n' "$@" > "$dir/$n.args"

out=""
has_stdin_config=0
args=("$@")
for ((i = 0; i < ${#args[@]}; i++)); do
  case "${args[$i]}" in
    -o) out="${args[$((i + 1))]}" ;;
    -K) [ "${args[$((i + 1))]}" = "-" ] && has_stdin_config=1 ;;
    --data-binary)
      f="${args[$((i + 1))]}"
      [ "${f:0:1}" = "@" ] && cp "${f:1}" "$dir/$n.body"
      ;;
  esac
done
if [ "$has_stdin_config" = 1 ]; then cat > "$dir/$n.stdin"; fi
if [ -n "$out" ] && [ "$out" != /dev/null ]; then printf '%s' "${FAKE_CURL_RESPONSE:-}" > "$out"; fi

read -r -a statuses <<<"${FAKE_CURL_STATUS:-200}"
idx=$((n - 1))
[ "$idx" -lt "${#statuses[@]}" ] || idx=$((${#statuses[@]} - 1))
printf '%s' "${statuses[$idx]}"
