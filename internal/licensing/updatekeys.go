package licensing

// 更新用の公開鍵の表（環境ごと）。kid → 32 バイトの Ed25519 公開鍵の標準 base64（パディングあり）。公開してよい値。
// アプリは更新ファイルの署名をこの表で検証する。表が空の環境では、更新の確認を使えない（ライセンスの確認は動く）。
//
// 鍵は運用者（悠太さん）が作り、ousiass-license の管理画面 A-07 に登録したあと、同じ値をここに入れる。
// 書式は 1 行 1 鍵 `"<kid>": "<base64>",`（正式版の CI が grep で読んで、署名に使う鍵がここにあるか確かめる
// .github/scripts/check-update-pubkey.sh。行の書き方・並びを変えない。kid は upd-nefos-inbox-<年>-<世代>）。
// ローテーションのあいだは古い鍵と新しい鍵を並べる。
//
// 秘密鍵・本物の値をコメントやテストに書かない。

// stagingUpdateKeys は staging（NEFOS_LICENSE_ENV=staging）の更新用の公開鍵。
var stagingUpdateKeys = map[string]string{
	"upd-nefos-inbox-2026-1": "dVEvHH3l+1WHOE4ecNYoda7aJkv7lwQUPWBYHU04N0w=",
}

// productionUpdateKeys は本番の更新用の公開鍵。
var productionUpdateKeys = map[string]string{
	"upd-nefos-inbox-2026-1": "CI9YSZHq5ECrhmK7zEDwFawwsuR6e4i1r4QL5sSTubk=",
}
