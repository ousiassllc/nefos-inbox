#!/usr/bin/env bash
# 更新用の秘密鍵（UPDATE_SIGNING_KEY）に対応する公開鍵と kid（UPDATE_SIGNING_KID）が、アプリに埋め込む表にあるかを確かめる。
# 無ければ失敗する（アプリが検証できない版を登録しないため）。
# 使い方: check-update-pubkey.sh [staging|production] [表のファイル]   （表の既定: internal/licensing/updatekeys.go）
# 環境（staging|production）を渡すと、その環境の表（`var <環境>UpdateKeys = map…{` から次の `}` まで）だけを読む。省略するとファイル全体を読む。
# 表は 1 行 1 鍵 `"<kid>": "<公開鍵 32 バイトの標準 base64>",`（gofmt の整列で : のあとの空白が増えてよい。// で始まる行は見ない）。
set +x
set -euo pipefail

env_name="${1:-}"
table="${2:-$(dirname "${BASH_SOURCE[0]}")/../../internal/licensing/updatekeys.go}"
case "$env_name" in
  "" | staging | production) ;;
  *) echo "環境は staging か production で渡す: $env_name" >&2; exit 2 ;;
esac
: "${UPDATE_SIGNING_KEY:?UPDATE_SIGNING_KEY が無い}"
: "${UPDATE_SIGNING_KID:?UPDATE_SIGNING_KID が無い}"
[ -f "$table" ] || { echo "公開鍵の表が無い: $table" >&2; exit 1; }
[[ "$UPDATE_SIGNING_KID" =~ ^[A-Za-z0-9._-]+$ ]] || { echo "UPDATE_SIGNING_KID の形が正しくない" >&2; exit 2; }

# Ed25519 の公開鍵の DER（SubjectPublicKeyInfo）は 44 バイトで、末尾の 32 バイトが公開鍵
der="$(printf '%s\n' "$UPDATE_SIGNING_KEY" | openssl pkey -pubout -outform DER 2>/dev/null | base64 -w0)" \
  || { echo "UPDATE_SIGNING_KEY から公開鍵を取れない（PEM の秘密鍵か確かめる）" >&2; exit 1; }
if [ "$(printf '%s' "$der" | base64 -d | wc -c | tr -d '[:space:]')" != 44 ]; then
  echo "UPDATE_SIGNING_KEY が Ed25519 の鍵ではない" >&2
  exit 1
fi
pub="$(printf '%s' "$der" | base64 -d | tail -c 32 | base64 -w0)"

# 対象の行: コメントを除き、環境を渡されたときはその環境の var ブロックの中だけ
rows() {
  if [ -z "$env_name" ]; then
    grep -vE '^[[:space:]]*//' "$table" || true
  else
    awk -v start="var ${env_name}UpdateKeys " '
      index($0, start) == 1 { inside = ($0 !~ /\}[[:space:]]*$/); next }
      inside && /^}/ { inside = 0 }
      inside { print }
    ' "$table" | grep -vE '^[[:space:]]*//' || true
  fi
}

if rows | grep -F "\"$UPDATE_SIGNING_KID\"" | tr -s ' \t' ' ' | grep -qF "\"$UPDATE_SIGNING_KID\": \"$pub\""; then
  echo "更新用の公開鍵は表にある: kid=$UPDATE_SIGNING_KID"
  exit 0
fi
echo "更新用の公開鍵が ${env_name:-いずれの環境} の表（$table）に無い:" >&2
echo "  \"$UPDATE_SIGNING_KID\": \"$pub\"," >&2
echo "（公開鍵は公開してよい値。UPDATE_SIGNING_KID は Secret のため、GitHub Actions のログでは kid の部分が *** と伏せ字になる。" >&2
echo "  kid は、鍵を作って A-07 に登録した悠太さんが知っているので、kid は悠太さんの値に読み替えて、この行を表に入れる PR を先に出す。" >&2
echo "  入れていない版はアプリが検証できないため、登録しない）" >&2
exit 1
