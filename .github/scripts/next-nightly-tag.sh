#!/usr/bin/env bash
# main の CI が成功したコミットに付ける nightly のタグを決める（release-plan.sh が使う。タグは GitHub Release を作るときに付く）。
# 使い方: next-nightly-tag.sh <コミット SHA>   （git リポジトリの中で、タグを取得し終えてから実行する）
# 日付（UTC の YYYYMMDD）は環境変数 NIGHTLY_DATE で渡せる（省略時は今日）。
# 標準出力（GITHUB_OUTPUT にそのまま追記できる形）:
#   action=create|reuse|skip
#   tag=vX.Y.Z-nightly.YYYYMMDD[.N]   （skip のときは空）
# - reuse : このコミットに nightly のタグが既にある。そのタグを返す（二重に付けない）
# - skip  : このコミットを含む、より新しい nightly か正式版のタグが既にある（古い実行が遅れて来た）。何もしない
# - create: 次の版 = 既存の正式版タグ（vX.Y.Z）の最大版の最後の数字 + 1（正式版が 1 つも無ければ v0.1.0。これまでの版の付け方と同じ）。
#           タグは v<次の版>-nightly.<日付>。同じ日の 2 回目以降は末尾に .2・.3 … を付ける
# 正式版のタグは手で付ける（nightly では付けない）。版の形に合わないタグ（v0.2.0-rc1 など）は無視する。
set -euo pipefail

sha="${1:?コミット SHA を渡す}"
sha="$(git rev-parse --verify "${sha}^{commit}")"
date="${NIGHTLY_DATE:-$(date -u +%Y%m%d)}"
if ! [[ "$date" =~ ^[0-9]{8}$ ]]; then
  echo "NIGHTLY_DATE は YYYYMMDD で渡す: $date" >&2
  exit 2
fi
release_re='^v[0-9]+\.[0-9]+\.[0-9]+$'
nightly_re='^v[0-9]+\.[0-9]+\.[0-9]+-nightly\.[0-9]{8}(\.[0-9]+)?$'

# tags <正規表現> [git tag --list の引数…]: 正規表現に合うタグだけを、版の昇順（-V）で並べる
tags() {
  local re="$1"
  shift
  { git tag --list "$@" | grep -E "$re" || true; } | sort -V
}

here="$(tags "$nightly_re" --points-at "$sha" | tail -n 1)"
if [ -n "$here" ]; then
  printf 'action=reuse\ntag=%s\n' "$here"
  exit 0
fi

if [ -n "$(tags "$nightly_re" --contains "$sha")" ] || [ -n "$(tags "$release_re" --contains "$sha")" ]; then
  printf 'action=skip\ntag=\n'
  exit 0
fi

latest="$(tags "$release_re" | tail -n 1)"
if [ -z "$latest" ]; then
  next="v0.1.0"
else
  next="${latest%.*}.$(( ${latest##*.} + 1 ))"
fi

# 同じ版・同じ日の nightly の最大の連番（無印 = 1）
base="${next}-nightly.${date}"
last=0
while IFS= read -r t; do
  [ -n "$t" ] || continue
  if [ "$t" = "$base" ]; then n=1; else n="${t##*.}"; fi
  if [ "$n" -gt "$last" ]; then last="$n"; fi
done < <(tags "^${next//./\\.}-nightly\\.${date}(\\.[0-9]+)?\$")

if [ "$last" -eq 0 ]; then
  tag="$base"
else
  tag="${base}.$((last + 1))"
fi
printf 'action=create\ntag=%s\n' "$tag"
