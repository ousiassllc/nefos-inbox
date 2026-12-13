#!/usr/bin/env bash
# next-nightly-tag.sh のテスト。実行: bash .github/scripts/next-nightly-tag_test.sh
set -euo pipefail
# Lefthook の pre-commit は GIT_DIR・GIT_INDEX_FILE などを渡す。残すと、下の git init・commit・tag・config が
# 一時リポジトリでなく実際のリポジトリに作用する（作業ブランチへ空コミットが入り、共有の .git/config が書き換わる）
# shellcheck disable=SC2046
unset $(git rev-parse --local-env-vars)

script="$(cd "$(dirname "$0")" && pwd)/next-nightly-tag.sh"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
cd "$work"
git init -q -b main .
git config user.email t@example.com
git config user.name t
git config commit.gpgsign false
git config tag.gpgsign false

fail=0
day=20261213
commit() { git commit -q --allow-empty -m "$1"; git rev-parse HEAD; }
check() { # 名前 日付 SHA 期待する出力（改行は / で書く）
  local got
  got="$(NIGHTLY_DATE="$2" bash "$script" "$3" | paste -sd/ -)"
  if [ "$got" = "$4" ]; then echo "ok   $1"; else echo "FAIL $1: got '$got' want '$4'"; fail=1; fi
}

c1="$(commit c1)"
check "正式版が無ければ v0.1.0 を次の版にする" $day "$c1" "action=create/tag=v0.1.0-nightly.$day"

git tag v1.0.5 "$c1"
c2="$(commit c2)"
check "正式版の最大 + 1 の版にする" $day "$c2" "action=create/tag=v1.0.6-nightly.$day"
check "正式版に含まれるコミットには付けない" $day "$c1" "action=skip/tag="

git tag v1.0.9 "$c1"
git tag v1.0.10 "$c1"
check "正式版の最大は数値で比べる（9 の次は 10）" $day "$c2" "action=create/tag=v1.0.11-nightly.$day"
git tag -d v1.0.9 v1.0.10 >/dev/null

git tag v1.0.6-rc1 "$c2"
git tag latest "$c2"
check "版の形でないタグは無視する" $day "$c2" "action=create/tag=v1.0.6-nightly.$day"
git tag -d v1.0.6-rc1 latest >/dev/null

check "日付は引数の環境変数で決まる" 20270101 "$c2" "action=create/tag=v1.0.6-nightly.20270101"

git tag "v1.0.6-nightly.$day" "$c2"
check "同じコミットに nightly があれば再利用する（二重に付けない）" $day "$c2" "action=reuse/tag=v1.0.6-nightly.$day"
check "再利用は日付が変わっても同じタグを返す" 20270101 "$c2" "action=reuse/tag=v1.0.6-nightly.$day"

c3="$(commit c3)"
check "同じ日の 2 回目は .2" $day "$c3" "action=create/tag=v1.0.6-nightly.$day.2"
check "別の日は連番なしの新しいタグ" 20261214 "$c3" "action=create/tag=v1.0.6-nightly.20261214"
git tag "v1.0.6-nightly.$day.2" "$c3"
c4="$(commit c4)"
check "同じ日の 3 回目は .3" $day "$c4" "action=create/tag=v1.0.6-nightly.$day.3"
git tag "v1.0.6-nightly.$day.3" "$c4"
for i in 4 5 6 7 8 9; do git tag "v1.0.6-nightly.$day.$i" "$c4"; done
c5="$(commit c5)"
check "連番は数値で比べる（.9 の次は .10）" $day "$c5" "action=create/tag=v1.0.6-nightly.$day.10"
for i in 4 5 6 7 8 9; do git tag -d "v1.0.6-nightly.$day.$i" >/dev/null; done

check "より新しい nightly に含まれていても、自分に nightly があれば再利用する" $day "$c3" "action=reuse/tag=v1.0.6-nightly.$day.2"
git tag -d "v1.0.6-nightly.$day.2" >/dev/null
check "より新しい nightly に含まれる古いコミットは何もしない（逆順に付けない）" $day "$c3" "action=skip/tag="

git tag "v1.0.6-nightly.$day.2" "$c3"
git tag v1.0.6 "$c4"
c6="$(commit c6)"
check "正式版を出したあとの nightly は次の版になる" $day "$c6" "action=create/tag=v1.0.7-nightly.$day"
check "正式版に含まれていても、自分に nightly があれば再利用する" $day "$(git rev-parse "$c4")" "action=reuse/tag=v1.0.6-nightly.$day.3"

git tag -a "v1.0.7-nightly.$day" -m annotated "$c6"
check "注釈付きの nightly も同じコミットなら再利用する" $day "$c6" "action=reuse/tag=v1.0.7-nightly.$day"

if NIGHTLY_DATE=2026-12-13 bash "$script" "$c6" >/dev/null 2>&1; then echo "FAIL 不正な日付を受けた"; fail=1; else echo "ok   不正な日付は失敗する"; fi

exit "$fail"
