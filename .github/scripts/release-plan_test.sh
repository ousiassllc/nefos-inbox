#!/usr/bin/env bash
# release-plan.sh のテスト。実行: bash .github/scripts/release-plan_test.sh
set -euo pipefail
# Lefthook の pre-commit が渡す GIT_DIR などを捨てる（next-nightly-tag_test.sh と同じ理由）
# shellcheck disable=SC2046
unset $(git rev-parse --local-env-vars)

script="$(cd "$(dirname "$0")" && pwd)/release-plan.sh"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
cd "$work"
git init -q -b main .
git config user.email t@example.com
git config user.name t
git config commit.gpgsign false
git config tag.gpgsign false
export NIGHTLY_DATE=20261213

fail=0
c1="$(git commit -q --allow-empty -m c1 && git rev-parse HEAD)"
c2="$(git commit -q --allow-empty -m c2 && git rev-parse HEAD)"
c3="$(git commit -q --allow-empty -m c3 && git rev-parse HEAD)"
# 正式版は origin/main の祖先だけ。main（c3）に入っていない枝のコミット（side）も作る
git update-ref refs/remotes/origin/main "$c3"
git checkout -q -b side "$c1"
side="$(git commit -q --allow-empty -m side && git rev-parse HEAD)"
git checkout -q main
git tag v1.0.5 "$c1"
git tag -a v1.0.10 -m annotated "$c1"
# nightly のタグ（正式版の最大の次の版ではない古いもの）と rc は、版の決め方に影響しない
git tag v1.0.4-nightly.20261201 "$side"
git tag v1.0.0-rc1 "$c1"

# check 名前 期待する出力（改行は / で書く） EVENT REF_TYPE REF_NAME INPUT SHA
check() {
  local got
  got="$(EVENT_NAME="$3" REF_TYPE="$4" REF_NAME="$5" INPUT_TAG="$6" SHA="$7" bash "$script" 2>/dev/null | paste -sd/ - || true)"
  if [ "$got" = "$2" ]; then echo "ok   $1"; else echo "FAIL $1: got '$got' want '$2'"; fail=1; fi
}
check_fails() { # 名前 EVENT REF_TYPE REF_NAME INPUT SHA
  if EVENT_NAME="$2" REF_TYPE="$3" REF_NAME="$4" INPUT_TAG="$5" SHA="$6" bash "$script" >/dev/null 2>&1; then
    echo "FAIL $1: 失敗するはずが成功した"; fail=1
  else echo "ok   $1"; fi
}

check "正式版のタグの push は正式版" "kind=release/tag=v1.0.5/version=1.0.5/sha=$c1/create_tag=false" push tag v1.0.5 "" "$c2"
check "注釈付きのタグもコミットに解決する" "kind=release/tag=v1.0.10/version=1.0.10/sha=$c1/create_tag=false" push tag v1.0.10 "" "$c2"
check "nightly 形のタグの push は何もしない" "kind=none/tag=v1.0.11-nightly.20261213/version=1.0.11-nightly.20261213/sha=/create_tag=false" push tag v1.0.11-nightly.20261213 "" "$c2"
check "rc のタグの push も何もしない" "kind=none/tag=v1.0.0-rc2/version=1.0.0-rc2/sha=/create_tag=false" push tag v1.0.0-rc2 "" "$c2"

# main への push は nightly。次の版は正式版の最大（v1.0.10）の次
check "main への push は nightly（正式版の最大の次の版）" "kind=nightly/tag=v1.0.11-nightly.20261213/version=1.0.11-nightly.20261213/sha=$c3/create_tag=false" push branch main "" "$c3"
git tag v1.0.11-nightly.20261213 "$c3"
check "同じコミットの再実行は同じ nightly のタグ" "kind=nightly/tag=v1.0.11-nightly.20261213/version=1.0.11-nightly.20261213/sha=$c3/create_tag=false" push branch main "" "$c3"
c4="$(git commit -q --allow-empty -m c4 && git rev-parse HEAD)"
git update-ref refs/remotes/origin/main "$c4"
check "同じ日の 2 回目の nightly は .2" "kind=nightly/tag=v1.0.11-nightly.20261213.2/version=1.0.11-nightly.20261213.2/sha=$c4/create_tag=false" push branch main "" "$c4"
check "より新しい nightly に含まれる古いコミットの push は何もしない" "kind=none/tag=main/version=main/sha=/create_tag=false" push branch main "" "$c2"
check "正式版のタグに含まれるコミットの push は何もしない" "kind=none/tag=main/version=main/sha=/create_tag=false" push branch main "" "$c1"

check "手動で既存の正式版のタグを指定（そのタグを ref に選ぶ）" "kind=release/tag=v1.0.5/version=1.0.5/sha=$c1/create_tag=false" workflow_dispatch tag v1.0.5 v1.0.5 "$c1"
check "手動でタグを空にすると、最大版 + 1 を ref の先頭に付ける" "kind=release/tag=v1.0.11/version=1.0.11/sha=$c4/create_tag=true" workflow_dispatch branch main "" "$c4"
check "手動のタグが空のとき nightly のタグは最大版に数えない" "kind=release/tag=v1.0.11/version=1.0.11/sha=$c4/create_tag=true" workflow_dispatch tag v1.0.5 "" "$c4"

check_fails "手動のタグと ref の先頭が違うと失敗（別のコミットの CI を通して出さない）" workflow_dispatch branch main v1.0.5 "$c2"
check_fails "手動の指定が無いタグ" workflow_dispatch branch main v1.0.99 "$c2"
check_fails "手動で nightly のタグは出せない" workflow_dispatch branch main v1.0.11-nightly.20261213 "$c2"
check_fails "手動で形の違うタグは失敗" workflow_dispatch branch main v1.0 "$c2"
check_fails "知らないイベントは失敗" workflow_call branch main v1.0.5 "$c2"
git tag v1.0.20 "$side"
check_fails "main に入っていないコミットの正式版のタグの push は失敗" push tag v1.0.20 "" "$side"
check_fails "main に入っていないコミットの既存タグの手動指定は失敗" workflow_dispatch tag v1.0.20 v1.0.20 "$side"
check_fails "main に入っていないコミットへ空タグの手動実行は失敗" workflow_dispatch branch side "" "$side"

# タグが無いリポジトリでは v0.1.0 から（これまでの版の付け方）
empty="$(mktemp -d)"
(
  cd "$empty"
  git init -q -b main .
  git config user.email t@example.com
  git config user.name t
  git config commit.gpgsign false
  s="$(git commit -q --allow-empty -m c && git rev-parse HEAD)"
  git update-ref refs/remotes/origin/main "$s"
  got="$(EVENT_NAME=workflow_dispatch REF_TYPE=branch REF_NAME=main INPUT_TAG="" SHA="$s" bash "$script" | paste -sd/ -)"
  want="kind=release/tag=v0.1.0/version=0.1.0/sha=$s/create_tag=true"
  if [ "$got" = "$want" ]; then echo "ok   正式版が無ければ v0.1.0"; else echo "FAIL 正式版が無ければ v0.1.0: got '$got'"; exit 1; fi
) || fail=1
rm -rf "$empty"

exit "$fail"
