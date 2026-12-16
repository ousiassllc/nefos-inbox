#!/usr/bin/env bash
# macos-keychain.sh のテスト。実行: bash .github/macos/macos-keychain_test.sh
# security と curl は PATH の先頭の偽物に差し替える（Mac もネットワークも要らない）。
# 偽の security は実機と同じく、「Developer ID の中間証明書 2 つが一時キーチェーンに入っていて、かつ一時キーチェーンが検索リストにある」ときだけ
# find-identity -v に Developer ID Application を出す（鎖が組めないと有効と判定されない、という実際の失敗の再現）。
set -euo pipefail

dir="$(cd "$(dirname "$0")" && pwd)"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
fail=0
ok() { echo "ok   $1"; }
ng() { echo "FAIL $1"; fail=1; }

team=84B73V7759
password=TESTPASSWORD-9f3a
p12b64="UDEyLVNFQ1JFVC1CWVRFUw=="
p8b64="UDgtU0VDUkVULUJZVEVT"

mkdir -p "$work/bin" "$work/certs"
# 署名用の証明書（自己署名の偽物）と、中間証明書の偽物（DER）
openssl req -x509 -newkey rsa:2048 -nodes -days 2 -keyout "$work/certs/key.pem" -out "$work/certs/sign.pem" \
  -subj "/UID=$team/CN=Developer ID Application: Test Co ($team)/OU=$team/O=Test Co/C=JP" >/dev/null 2>&1
for n in DeveloperIDCA DeveloperIDG2CA; do
  openssl req -x509 -newkey rsa:2048 -nodes -days 2 -keyout "$work/certs/$n.key" -out "$work/certs/$n.pem" \
    -subj "/CN=Fake $n/OU=Apple Certification Authority/O=Apple Inc./C=US" >/dev/null 2>&1
  openssl x509 -in "$work/certs/$n.pem" -outform DER -out "$work/certs/$n.cer"
done
printf 'not a certificate' > "$work/certs/NOTCERT.cer"

cat > "$work/bin/curl" <<'EOF'
#!/usr/bin/env bash
# 偽の curl: 最後の引数の URL の名前のファイルを -o に書く。FAKE_CURL_FAIL に含まれる名前は失敗、FAKE_CURL_NOTCERT に含まれる名前は証明書でない中身を返す
set -euo pipefail
args=("$@")
out="" url="${args[$((${#args[@]} - 1))]}"
for ((i = 0; i < ${#args[@]}; i++)); do
  [ "${args[$i]}" = "-o" ] && out="${args[$((i + 1))]}"
done
echo "$url" >> "$FAKE_DIR/curl-urls"
name="${url##*/}"
case " ${FAKE_CURL_FAIL:-} " in *" $name "*) exit 22 ;; esac
case " ${FAKE_CURL_NOTCERT:-} " in *" $name "*) name=NOTCERT.cer ;; esac
cp "$FAKE_CERTS/$name" "$out"
EOF

cat > "$work/bin/security" <<'EOF'
#!/usr/bin/env bash
# 偽の security。状態は $FAKE_DIR に置く（list: 検索リスト 1 行 1 パス、imported: 入れた .cer の名前）
set -euo pipefail
echo "$*" >> "$FAKE_DIR/security-calls"
cmd="$1"; shift
last="${*: -1}"
case "$cmd" in
  create-keychain) : > "$last" ;;
  set-keychain-settings | unlock-keychain | set-key-partition-list) ;;
  import)
    file="$1"
    case "$file" in
      *.cer) echo "${file##*/}" >> "$FAKE_DIR/imported" ;;
      *) echo "p12 を入れた" >> "$FAKE_DIR/imported-p12" ;;
    esac
    ;;
  list-keychains)
    if [ "${3:-}" = "-s" ]; then
      shift 3
      printf '%s\n' "$@" > "$FAKE_DIR/list"
    else
      while IFS= read -r l; do printf '    "%s"\n' "$l"; done < "$FAKE_DIR/list"
    fi
    ;;
  find-identity)
    verbose=0
    for a in "$@"; do [ "$a" = "-v" ] && verbose=1; done
    [ "$verbose" = 1 ] && [ "${FAKE_VERBOSE_FAIL:-}" = 1 ] && exit 1
    kc="$last"
    chain=0
    if [ "${FAKE_NEVER_VALID:-}" != 1 ] && [ -f "$FAKE_DIR/imported" ] \
      && grep -qx DeveloperIDCA.cer "$FAKE_DIR/imported" && grep -qx DeveloperIDG2CA.cer "$FAKE_DIR/imported" \
      && grep -qxF "$kc" "$FAKE_DIR/list"; then chain=1; fi
    line="  1) 0123456789ABCDEF0123456789ABCDEF01234567 \"Developer ID Application: Test Co ($FAKE_TEAM)\""
    if [ "$verbose" = 1 ]; then
      if [ "$chain" = 1 ]; then echo "$line"; echo "     1 valid identities found"; else echo "     0 valid identities found"; fi
    else
      echo "$line"
      [ "$chain" = 1 ] || echo "                      CSSMERR_TP_NOT_TRUSTED"
      echo "     1 identities found"
    fi
    ;;
  find-certificate) cat "$FAKE_CERTS/sign.pem" "$FAKE_CERTS/DeveloperIDG2CA.pem" ;;
  delete-keychain)
    rm -f "$1"
    grep -vxF "$1" "$FAKE_DIR/list" > "$FAKE_DIR/list.new" || true
    mv "$FAKE_DIR/list.new" "$FAKE_DIR/list"
    ;;
  *) echo "偽の security が知らないコマンド: $cmd" >&2; exit 99 ;;
esac
EOF
chmod +x "$work/bin/curl" "$work/bin/security"

# run [VAR=値 ...] : setup を流す。$fake に状態、$out に出力、$code に終了コード、$temp に RUNNER_TEMP
run() {
  fake="$(mktemp -d "$work/fake.XXXX")"
  temp="$(mktemp -d "$work/temp.XXXX")"
  : > "$temp/env"
  printf '%s\n' /Users/runner/Library/Keychains/login.keychain-db "/Library/Keychains/Other Dir/shared.keychain-db" > "$fake/list"
  cp "$fake/list" "$fake/list.orig"
  code=0
  out="$(env "$@" PATH="$work/bin:$PATH" FAKE_DIR="$fake" FAKE_CERTS="$work/certs" FAKE_TEAM="$team" \
    RUNNER_TEMP="$temp" GITHUB_ENV="$temp/env" APPLE_TEAM_ID="$team" \
    MACOS_CERTIFICATE_P12_BASE64="$p12b64" MACOS_CERTIFICATE_PASSWORD="$password" APPLE_API_KEY_P8_BASE64="$p8b64" \
    bash "$dir/macos-keychain.sh" setup 2>&1)" || code=$?
}
teardown() {
  env PATH="$work/bin:$PATH" FAKE_DIR="$fake" FAKE_CERTS="$work/certs" FAKE_TEAM="$team" RUNNER_TEMP="$temp" \
    bash "$dir/macos-keychain.sh" teardown
}

# 1. 成功: 中間証明書が入り、検索リストに足され、Developer ID Application が選ばれる
run
if [ "$code" = 0 ] && grep -qx 'MACOS_SIGN_IDENTITY=0123456789ABCDEF0123456789ABCDEF01234567' "$temp/env"; then
  ok "中間証明書と検索リストで Developer ID Application が見つかり、GITHUB_ENV に書く"
else ng "成功の経路: code=$code $out"; fi
if [ "$(sort "$fake/imported")" = "$(printf 'DeveloperIDCA.cer\nDeveloperIDG2CA.cer')" ]; then ok "Developer ID の中間証明書 2 つを一時キーチェーンに入れた"; else ng "入れた証明書: $(cat "$fake/imported")"; fi
if [ "$(cat "$fake/curl-urls")" = "$(printf 'https://www.apple.com/certificateauthority/DeveloperIDCA.cer\nhttps://www.apple.com/certificateauthority/DeveloperIDG2CA.cer')" ]; then
  ok "Apple の公式 URL から取る"
else ng "URL: $(cat "$fake/curl-urls")"; fi
for n in DeveloperIDCA DeveloperIDG2CA; do
  sha="$(shasum -a 256 "$work/certs/$n.cer" | awk '{ print $1 }')"
  if grep -qF "$n.cer sha256=$sha" <<<"$out"; then ok "$n の sha256 をログに出す"; else ng "sha256 が無い: $n"; fi
done
if [ "$(tail -n 1 "$fake/list")" = "$temp/nefos-sign.keychain-db" ] && [ "$(head -n 2 "$fake/list")" = "$(cat "$fake/list.orig")" ]; then
  ok "一時キーチェーンは検索リストの末尾に足す（元の 2 つはそのまま。空白入りのパスも）"
else ng "検索リスト: $(cat "$fake/list")"; fi
teardown
if cmp -s "$fake/list" "$fake/list.orig" && [ ! -e "$temp/nefos-sign.keychain-db" ] && [ ! -e "$temp/nefos-sign.keychain-list" ] && [ ! -e "$temp/nefos-sign.certs" ]; then
  ok "teardown で検索リストが元に戻り、キーチェーンと一時ファイルが消える"
else ng "teardown 後: $(cat "$fake/list")"; fi
teardown
if cmp -s "$fake/list" "$fake/list.orig"; then ok "teardown は何度呼んでもよい"; else ng "2 回目の teardown でリストが変わった"; fi

# 2. 中間証明書が取れない: 止まり、リストは変えず（元のまま）、キーチェーンも残さない
run FAKE_CURL_FAIL=DeveloperIDG2CA.cer
if [ "$code" != 0 ] && grep -q '中間証明書を取れない' <<<"$out" && grep -q DeveloperIDG2CA.cer <<<"$out" && ! grep -q 'MACOS_SIGN_IDENTITY' "$temp/env"; then
  ok "中間証明書が取れなければ止まって報告する"
else ng "取得失敗: code=$code $out"; fi
if cmp -s "$fake/list" "$fake/list.orig" && [ ! -e "$temp/nefos-sign.keychain-db" ]; then ok "取得失敗でも検索リストは元のまま、キーチェーンも残らない"; else ng "取得失敗の後始末"; fi

# 3. 取ったファイルが証明書でない（エラーページなど）
run FAKE_CURL_NOTCERT=DeveloperIDCA.cer
if [ "$code" != 0 ] && grep -q '証明書（DER）ではない' <<<"$out" && [ ! -e "$fake/imported" ]; then ok "証明書でないファイルは入れずに止まる"; else ng "非証明書: code=$code $out"; fi

# 4. それでも見つからない: -v なしの一覧と証明書の名前を出して失敗する。秘密・中身は出さない
run FAKE_NEVER_VALID=1
if [ "$code" != 0 ] && grep -q "Team ID $team の Developer ID Application の証明書が無い" <<<"$out"; then ok "見つからなければ今までどおり失敗する"; else ng "見つからない: code=$code"; fi
if grep -q 'CSSMERR_TP_NOT_TRUSTED' <<<"$out" && grep -q "Developer ID Application: Test Co ($team)" <<<"$out"; then ok "-v なしの find-identity の一覧を出す"; else ng "一覧が無い: $out"; fi
if grep -qF "名前: Developer ID Application: Test Co ($team) / Team ID: $team / 発行者: Developer ID Application: Test Co ($team)" <<<"$out" \
  && grep -qF "名前: Fake DeveloperIDG2CA / Team ID: Apple Certification Authority / 発行者: Fake DeveloperIDG2CA" <<<"$out"; then
  ok "証明書の名前・Team ID・発行者を出す"
else ng "証明書の名前: $out"; fi
if grep -qE 'BEGIN|PRIVATE|CERTIFICATE-----' <<<"$out" || grep -qF -e "$password" -e "$p12b64" -e "$p8b64" <<<"$out"; then
  ng "証明書・鍵・パスワード・secret がログに出た"
else ok "証明書・鍵の中身、パスワード、secret は出さない"; fi
if cmp -s "$fake/list" "$fake/list.orig" && [ ! -e "$temp/nefos-sign.keychain-db" ] && [ ! -e "$temp/nefos-sign.certs" ]; then ok "失敗しても検索リストを戻し、キーチェーンを消す"; else ng "失敗後の後始末: $(cat "$fake/list")"; fi

# 4b. find-identity -v 自体が非 0 で終わっても、止まらずに診断を出してから失敗する
run FAKE_VERBOSE_FAIL=1
if [ "$code" != 0 ] && grep -q '1 identities found' <<<"$out" && grep -qF "名前: Developer ID Application: Test Co ($team)" <<<"$out" && cmp -s "$fake/list" "$fake/list.orig"; then
  ok "find-identity -v が非 0 でも診断を出し、後始末して失敗する"
else ng "find-identity -v の非 0: code=$code $out"; fi

# 5. 必須の環境変数が無ければ失敗
code=0
env -u MACOS_CERTIFICATE_PASSWORD PATH="$work/bin:$PATH" RUNNER_TEMP="$work" GITHUB_ENV="$work/env" bash "$dir/macos-keychain.sh" setup >/dev/null 2>&1 || code=$?
if [ "$code" != 0 ]; then ok "環境変数が無ければ失敗"; else ng "環境変数なしで成功した"; fi

exit "$fail"
