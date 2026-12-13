#!/usr/bin/env bash
# Taskfile の版（APP_VERSION・NUM_VERSION）のテスト。実行: bash .github/scripts/taskfile-version_test.sh
# nightly（X.Y.Z-nightly.YYYYMMDD[.N]）の VERSION で、
#   - 実行ファイルの -X main.version と成果物の名前には VERSION がそのまま入る（アプリが正式版でないと分かる）
#   - exe・インストーラー・Info.plist・Android の versionName には数値の X.Y.Z だけが入る（nefos-spec では、この切り出しが
#     0.0.0 に落ちる不具合があった。#461）
# を --dry（コマンドを実行せず、展開した結果だけを出す）で確かめる。wails3（PATH に無ければ WAILS3 で指定）が要る。
set -euo pipefail

root="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$root"
wails3="${WAILS3:-wails3}"
export CGO_ENABLED=0

fail=0
dry() { # VERSION（空なら未設定） タスク名… ・終了コードに関わらず出力を返す
  local version="$1"
  shift
  if [ -n "$version" ]; then
    "$wails3" task --dry "$@" VERSION="$version" 2>&1 || true
  else
    env -u VERSION "$wails3" task --dry "$@" 2>&1 || true
  fi
}
check() { # 名前 期待する文字列 VERSION タスク名…
  local name="$1" want="$2" out
  out="$(dry "${@:3}")"
  if grep -qF -- "$want" <<<"$out"; then echo "ok   $name"; else echo "FAIL $name: '$want' が出力に無い"; tail -3 <<<"$out"; fail=1; fi
}
check_fails() { # 名前 VERSION タスク名…（前提条件で失敗すること）
  local name="$1" out
  out="$(dry "${@:2}")"
  if grep -q 'precondition not met' <<<"$out"; then echo "ok   $name"; else echo "FAIL $name: 失敗するはずが通った"; fail=1; fi
}

nightly=1.0.73-nightly.20261213
second=1.0.73-nightly.20261213.2

check "正式版の版は main.version にそのまま入る" "-X main.version=1.0.73\"" 1.0.73 windows:build
check "nightly の版は main.version にそのまま入る" "-X main.version=$nightly\"" "$nightly" windows:build
check "同じ日の 2 回目の nightly の版も main.version にそのまま入る" "-X main.version=$second\"" "$second" windows:build
check "nightly の exe のリソースの版は X.Y.Z" "'1.0.73' '1.0.73' '1.0.73' '1.0.73'" "$nightly" windows:generate:info
check "同じ日の 2 回目の nightly も X.Y.Z" "'1.0.73' '1.0.73' '1.0.73' '1.0.73'" "$second" windows:generate:info
check "nightly のインストーラーの版は X.Y.Z" "-DVERSION=1.0.73 " "$nightly" windows:installer:nsis
check "nightly のインストーラーの名前は版がそのまま入る" "bin/nefos-inbox-v$nightly-windows-amd64-setup.exe" "$nightly" windows:installer:nsis
check "nightly の Info.plist の版は X.Y.Z" "Set :CFBundleVersion 1.0.73\" -c \"Set :CFBundleShortVersionString 1.0.73\"" "$nightly" darwin:create:app:bundle
check "nightly の macOS の zip の名前は版がそのまま入る" "bin/nefos-inbox-v$nightly-macos-arm64.zip" "$nightly" darwin:zip ARCH=arm64
check "nightly の Android の versionName は X.Y.Z" "\"jp.ousias.hitomado\" \"1.0.73\"" "$nightly" android:verify
check "VERSION が無ければ 0.0.0" "-X main.version=0.0.0\"" "" windows:build

check_fails "先頭に v が付いた版は失敗する" v1.0.1 windows:build
check_fails "数字 3 つでも nightly でもない版は失敗する" 1.0.1-foo windows:build
check_fails "日付が 8 桁でない nightly は失敗する" 1.0.1-nightly.2026121 windows:build

exit "$fail"
