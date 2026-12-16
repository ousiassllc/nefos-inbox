#!/usr/bin/env bash
# リリースまわりのスクリプト（.github/scripts/）のテストをまとめて流す。ci.yml の test ジョブと `task test` が呼ぶ。
# 実行: bash .github/scripts/release-scripts_test.sh
# 1 つが落ちても残りを流し、落ちたものの名前を最後に並べて失敗する。
set -uo pipefail

dir="$(cd "$(dirname "$0")" && pwd)"
failed=()
for name in next-nightly-tag release-plan check-release-names check-update-pubkey sign-update-file r2-put register-release macos-keychain; do
  echo "== ${name}_test.sh"
  bash "$dir/${name}_test.sh" || failed+=("$name")
done

if [ "${#failed[@]}" -gt 0 ]; then
  echo "失敗したテスト: ${failed[*]}" >&2
  exit 1
fi
