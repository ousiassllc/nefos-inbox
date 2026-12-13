#!/usr/bin/env bash
# release.yml の plan ジョブ: 何をリリースするか（種別・タグ・版・コミット）を決めて検査する。
# 環境変数:
#   EVENT_NAME  github.event_name（push / workflow_dispatch）
#   REF_TYPE    github.ref_type（push のとき。branch = main への push、tag = タグの push）
#   REF_NAME    github.ref_name（push のときのブランチ名・タグ名）
#   INPUT_TAG   inputs.tag（workflow_dispatch の既存の正式版タグ。空なら次の正式版のタグを付ける。タグを入れるときは、Use workflow from でそのタグも選ぶ）
#   SHA         github.sha（push のコミット。workflow_dispatch で選んだ ref の先頭のコミット。タグを付ける先）
#   RELEASE_BASE_REF  正式版のコミットが祖先でなければならない ref（省略時 origin/main）
#   NIGHTLY_DATE      nightly のタグの日付（YYYYMMDD。省略時は今日の UTC。テスト用）
# 標準出力（GITHUB_OUTPUT にそのまま追記できる形）:
#   kind=release|nightly|none   （none: 何もしない。正式版の形でないタグの push、既に nightly のあるコミットより古い実行）
#   tag=vX.Y.Z[-nightly.YYYYMMDD[.N]]
#   version=タグから v を除いたもの（アプリの版）
#   sha=ビルドするコミット
#   create_tag=true|false   （true: タグがまだ無く、release.yml の create-tag ジョブが sha に付ける。workflow_dispatch でタグを空にしたときだけ）
# - main への push は nightly（タグは next-nightly-tag.sh が決める。GitHub Release を作るときに付く）
# - 正式版のタグは ^v[0-9]+\.[0-9]+\.[0-9]+$ だけ。正式版のコミットが origin/main の祖先（main の履歴にある）でなければ失敗する
# - nightly は手動の実行では出せない（main の CI が成功すると自動で出る）
# git リポジトリの中で、タグと main（origin/main）を取得し終えてから実行する。
set -euo pipefail

event="${EVENT_NAME:?EVENT_NAME を渡す}"
release_re='^v[0-9]+\.[0-9]+\.[0-9]+$'
nightly_re='^v[0-9]+\.[0-9]+\.[0-9]+-nightly\.[0-9]{8}(\.[0-9]+)?$'
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

emit() { # kind tag sha create_tag
  printf 'kind=%s\ntag=%s\nversion=%s\nsha=%s\ncreate_tag=%s\n' "$1" "$2" "${2#v}" "$3" "$4"
}
base_ref="${RELEASE_BASE_REF:-origin/main}"
# 正式版のコミットが main の履歴にあること（main に入っていないブランチのコミットを正式版にしない）
require_on_main() { # コミット
  git rev-parse --verify --quiet "$base_ref^{commit}" >/dev/null || {
    echo "$base_ref が見つからない（main を取得してから実行する）" >&2
    return 1
  }
  git merge-base --is-ancestor "$1" "$base_ref" || {
    echo "コミット $1 は $base_ref の履歴に無い。正式版は main に入ったコミットだけ出せる" >&2
    return 1
  }
}
emit_release() { # タグ コミット create_tag
  require_on_main "$2"
  emit release "$1" "$2" "$3"
}
tag_commit() { # タグが指すコミット。無ければ失敗
  git rev-parse --verify --quiet "refs/tags/$1^{commit}" || {
    echo "タグ $1 が見つからない" >&2
    return 1
  }
}

if [ "$event" = push ]; then
  ref_name="${REF_NAME:?REF_NAME を渡す}"
  if [ "${REF_TYPE:?REF_TYPE を渡す}" = branch ]; then
    # main への push は nightly。このコミットに nightly のタグが既にあれば同じタグ（再実行）、
    # より新しい nightly・正式版に含まれる古いコミットなら何もしない（古い実行が遅れて来た）
    sha="${SHA:?SHA を渡す}"
    next="$(bash "$here/next-nightly-tag.sh" "$sha")"
    action="$(sed -n 's/^action=//p' <<<"$next")"
    tag="$(sed -n 's/^tag=//p' <<<"$next")"
    case "$action" in
      create | reuse) emit nightly "$tag" "$sha" false ;;
      *) emit none "$ref_name" "" false ;;
    esac
  elif [[ "$ref_name" =~ $release_re ]]; then
    emit_release "$ref_name" "$(tag_commit "$ref_name")" false
  else
    # 正式版の形でないタグ（rc など）の push は何もしない
    emit none "$ref_name" "" false
  fi
  exit 0
fi

if [ "$event" != workflow_dispatch ]; then
  echo "想定外のイベント: $event（push か workflow_dispatch）" >&2
  exit 1
fi

tag="${INPUT_TAG:-}"
if [ -z "$tag" ]; then
  # タグを空にした手動の実行: 選んだ ref の先頭のコミットに、次の正式版のタグ（最大版の最後の数字 + 1）を付ける
  latest="$({ git tag --list | grep -E "$release_re" || true; } | sort -V | tail -n 1)"
  if [ -z "$latest" ]; then
    tag="v0.1.0"
  else
    tag="${latest%.*}.$(( ${latest##*.} + 1 ))"
  fi
  emit_release "$tag" "${SHA:?SHA を渡す}" true
elif [[ "$tag" =~ $release_re ]]; then
  commit="$(tag_commit "$tag")"
  # 後続の CI・ビルドは選んだ ref のコミット（SHA）で動く。ビルドするコミット（タグ）と同じでなければ、別のコミットの CI を通して出してしまう
  if [ "$commit" != "${SHA:?SHA を渡す}" ]; then
    echo "タグ $tag（$commit）と、選んだ ref の先頭（$SHA）が違う。Run workflow の Use workflow from で、そのタグを選ぶ" >&2
    exit 1
  fi
  emit_release "$tag" "$commit" false
elif [[ "$tag" =~ $nightly_re ]]; then
  echo "nightly のタグ $tag は手動の実行では出せない（main の CI が成功すると自動で出る）" >&2
  exit 1
else
  echo "タグの形が正しくない: $tag（正式版は vX.Y.Z）" >&2
  exit 1
fi
