<h1>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/lockup-hitomado-dark.svg">
    <img src="docs/assets/lockup-hitomado-light.svg" alt="Nefos Inbox" width="480">
  </picture>
</h1>

複数の Gmail／Google Workspace アドレスを 1 つの統合受信箱で扱い、**受信したアカウントから正しい送信元で返信できる**デスクトップアプリ（Windows・macOS〔Apple シリコン〕。Android は試験段階の検証用配布）。アカウント切替と送信元の取り違えをなくすことが目的です。

旧称は Hitomado です。v0.1.46 までの Hitomado から上書き更新すると、データ（`%APPDATA%\Hitomado\` → `%APPDATA%\Nefos Inbox\`）・資格情報・インストール先・ショートカットは、新しい名前へ自動で引っ越します（再ログインは要りません）。アプリ ID（`jp.ousias.hitomado`）だけは、上書き更新を保つため変えていません。

- 公開者のメール用のサーバーは持ちません。通信は利用者の PC と Google／AI プロバイダ（任意）の間で完結します。例外は、Ousiass のライセンス基盤 ousiass-license（`license.ousiass.com`。ライセンスの有効化・確認とアプリの更新だけ。メールの内容は送りません）です。
- Gmail の制限付きスコープの審査（CASA）を避けるため、**利用者が自分の Google Cloud で OAuth クライアントを作る**方式（BYO OAuth）です。手順は [OAuth クライアントの作り方](#oauth-クライアントの作り方) を参照してください。
- ソースのライセンス: [AGPL-3.0](LICENSE)。依存ライブラリのライセンス表記（MPL-2.0 の依存のソース入手先を含む）は [NOTICE](NOTICE)（nightly の Release にも添付。インストール先には `NOTICE.txt` として入ります）
- 製品のライセンス（キー）: ousiass-license で発行されたキーを、設定の「ライセンス」タブ（Android では出ません）で有効にします。起動時と 24 時間ごとに確認し、サーバーに届かなくても保存済みのリースで 7 日間は使えます。この版は状態を表示して案内するだけで、キーが無い・停止中でも機能は止めません。購入・キーの発行・支払いは ousiass-license の側です。

## 主な機能

- 複数アカウントの統合受信箱（アカウント色・名前チップ・未読・添付アイコン、アカウントフィルタ、未読のみ）
- スレッド閲覧（HTML 本文はサニタイズして `sandbox` iframe で表示。リモート画像は既定でブロック）
- 既読／未読・アーカイブ・ゴミ箱（完全削除はしません）
- 返信・全員に返信・転送・送信してアーカイブ。**返信・転送の送信元は受信アカウントに固定**され、送信前に送信元を確認するダイアログが出ます（設定で省けますが、警告があるときは常に出ます）
- 新規作成（送信元を選択）、アカウント別署名、添付（合計 25MB まで）、宛先オートコンプリート、Gmail 下書き同期
- Gmail 検索クエリを全アカウント横断で実行
- 新着のデスクトップ通知とトレイ常駐
- Inbox Zero（任意。ボタンを押したときだけ、設定の「機能ごとに使う AI」で選んだ AI〔TypeSafe AI・OpenAI など〕で広告・カレンダーの招待や通知・通知・ニュースレターのメールを選び、確認の一覧でチェックしたものだけをまとめてアーカイブ。返信済み〔最後のメールが自分の送信〕の検出だけは端末内で行います）
- AI で返信を下書き（任意。ボタンを押したときだけ生成し、送信は必ず人が行います）。Anthropic・OpenAI 互換の API キーのほか、**ChatGPT のプラン（Sign in with ChatGPT）**でもログインして使えます。モデルは API キーの登録後に取得した一覧から選べます。**Windows 版では、メールの内容を PC の外へ出さない「ローカルAI（Ollama）」も選べます**（[ローカルAI](#ローカルaiollamawindows-のみ)）
- MCP でエージェントとつなげる（Windows 版のみ。既定はオフ・トークン必須。状態・ログ・メールの読み取りと返信の下書き作成まで。**送信はできません**）。詳しくは [docs/mcp.md](docs/mcp.md)
- エラーとログの記録（Go とフロントの両方。トークン・本文・件名・宛先は残しません）
- ライト／ダークテーマ、Gmail 互換のキーボードショートカット

## インストール

1. [Releases](https://github.com/ousiassllc/nefos-inbox/releases) から最新の nightly（prerelease。`vX.Y.Z-nightly.YYYYMMDD`）の `nefos-inbox-<タグ>-windows-amd64-setup.exe` をダウンロードします。同じ Release の `SHA256SUMS.txt` でハッシュを確認できます（PowerShell: `Get-FileHash .\nefos-inbox-<タグ>-windows-amd64-setup.exe -Algorithm SHA256`）。正式版（`vX.Y.Z`）は GitHub には出さず、ousiass-license で配ります。正式版の初回のインストールの配り方は未決で、当面は nightly のインストーラーを入れます（nightly を入れた人は自動では更新されません）。
2. ダウンロードしたインストーラーを実行します。**管理者権限は要りません**。利用者ごとに `%LOCALAPPDATA%\Programs\Nefos Inbox` へ入ります（インストール先は画面で変えられます。旧名の Hitomado が入っていたときは、その場所・ショートカットを片づけて、こちらへ替わります）。初回は [SmartScreen の警告](#smartscreen-の警告について)が出ることがあります。
   - スタートメニューに「Nefos Inbox」が登録されます。デスクトップのショートカットは、インストール時に選んだときだけ作られます。
   - WebView2 ランタイムが無い PC では、インストーラーが一緒に入れます。
3. スタートメニューの「Nefos Inbox」から起動します。初回は [OAuth クライアントを作成](#oauth-クライアントの作り方)し、アプリの設定 → OAuth クライアントに登録してから、アカウントを追加します。

動作環境: Windows 10（1809 以降）／Windows 11（x64。ARM64 の Windows 11 では x64 エミュレーションで動きます。ARM64 の Windows 10 は対象外）。WebView2 ランタイムが必要です（Windows 11 は標準搭載。未導入ならインストーラーが入れます）。

Android の試験版（検証用）と macOS 版は、[Android 版](#android-版試験段階検証用)・[macOS 版](#macos-版apple-シリコン)を参照してください。

### 更新

- アプリの更新は ousiass-license 経由です（Windows〔x64〕と macOS〔Apple シリコン〕の**正式版**だけ。nightly と開発ビルドは更新しません）。起動時・6 時間ごと・設定の「更新を確認」で新しい版を確認し（設定でオフにできます）、あれば画面上部の帯と設定の「ライセンス」タブに「新しい版 {Version} があります（今は {AppVersion}）」とリリースノート・大きさを表示します。**自動では入れ替えず、強制もしません**。「今すぐ更新」を押したときだけ、更新ファイルをダウンロードして大きさ・SHA-256・署名を検証し、アプリを終了して入れ替え、新しい版を起動します（送信中・下書きの保存中は入れ替えません。検証に合わないファイルは捨てて入れ替えません。失敗しても元の版のまま使えます）。「あとで」を押すと、同じ版の帯は次の起動まで出ません。設定の「自動アップデート」（既定オン）がオンなら、新しい版を先にダウンロードして検証しておき、「再起動して更新」ですぐ入れ替えられます。
- 旧名の `hitomado-*-setup.exe` の添付は外しました。旧い版（v0.1.58 以前。GitHub Releases で更新を確認していた版）は、更新の確認先が ousiass-license に切り替わるので追従できなくなります（利用者は開発者ご自身だけなので、移行の手順は用意しません）。
- 手で更新するときは、新しい版のインストーラーをそのまま実行します（**上書きインストール**）。前回の場所に入り、データ・アカウント・設定はそのまま残ります。Nefos Inbox が起動中なら、タスクトレイのアイコンから「終了」してから実行してください（起動中はインストーラーが先へ進めません）。
- 版番号は、インストーラー・アプリの設定画面・「アプリと機能」・`nefos-inbox.exe` のプロパティで同じ値です。

### アンインストール

「設定 → アプリ → インストールされているアプリ」（Windows 10 は「アプリと機能」）の「Nefos Inbox」からアンインストールできます。Nefos Inbox を終了してから実行してください。

アンインストールで消えるのは、プログラム本体・ショートカット・登録情報だけです。**利用者のデータは消しません**。再インストールすればアカウントを登録し直さずに使えます。

| 残るもの | 場所 | 内容 |
|----------|------|------|
| DB・設定・ログ | `%APPDATA%\Nefos Inbox\` | メタデータのキャッシュ、アカウント・設定、ログ |
| ローカルAI（導入した場合） | `%LOCALAPPDATA%\Nefos Inbox\localai\ollama\` | Ollama 本体とモデル（数 GB）。設定 → AI → ローカルAI の「ローカルAIを削除」で消せます。アンインストールでは消えません |
| 資格情報 | Windows 資格情報マネージャー（「Windows 資格情報」の `Nefos Inbox:` で始まる項目） | リフレッシュトークン、OAuth クライアントシークレット、AI の API キー、ChatGPT ログインのトークン |

完全に消したいときは、先にアプリの設定でアカウントを削除し（Google 側のトークンも失効します）、ローカルAIを導入していれば先に設定で「ローカルAIを削除」し、アンインストール後に `%APPDATA%\Nefos Inbox\` を削除し、資格情報マネージャーに `Nefos Inbox:` で始まる項目が残っていれば削除してください。

### SmartScreen の警告について

Windows 版は**コード署名をまだしていません**（Microsoft の審査待ち。署名できたら対応します）。インストーラー・アプリの初回実行時（とダウンロード直後）に「Windows によって PC が保護されました」という SmartScreen の警告が出ることがあります。

1. 警告画面の **「詳細情報」** をクリックします。
2. 表示された **「実行」** をクリックします。

ダウンロード元が [公式の Releases](https://github.com/ousiassllc/nefos-inbox/releases) であることと、`SHA256SUMS.txt` のハッシュが一致することを確認してから実行してください。

#### スマート アプリ コントロールが有効な Windows 11 の場合

Windows 11 の**スマート アプリ コントロール（Smart App Control）が「オン」**の PC では、署名の無いインストーラーが、上の「詳細情報」→「実行」の手順が出ないまま**ブロックされて実行できない**ことがあります（v0.1.32 のインストーラーで報告があります）。現在の Microsoft の説明によると、スマート アプリ コントロールは、クラウドの判定でアプリの安全性を確信できないとき、署名が無い（または無効な）アプリを「信頼できない」としてブロックします。**アプリ 1 つだけを許可する方法は無く**、Microsoft が示す対処は、スマート アプリ コントロールをオフにするか、開発元に署名を求めることです。このアプリは署名をしない方針なので、ブロックされた場合の選択肢は次のとおりです。

- **スマート アプリ コントロールをオフにして、インストールする**: Windows セキュリティ → **アプリとブラウザー コントロール** → **スマート アプリ コントロールの設定**で「オフ」にします。署名の無い他のアプリへの保護も外れます。オフにしたあとで再びオンにできるかは、Microsoft の説明がページや Windows の更新で食い違っています（「アプリとブラウザー コントロール」のページは新規インストールの Windows 11 だけで使え、リセットか再インストールが要るとし、FAQ は最近の更新で再インストールなしにオン／オフを切り替えられるとしています）。**お使いの Windows で再びオンにできるかを、オフにする前に Microsoft の最新の説明で確認してください**。
- **スマート アプリ コントロールをオフにしない場合は、このアプリを使えません**。

スマート アプリ コントロールが「評価モード」のあいだは、何もブロックされません。Windows 10 にはこの機能はありません。詳しくは Microsoft の公式ドキュメントを参照してください。

- [スマート アプリ コントロールの FAQ（Smart App Control Frequently Asked Questions）](https://support.microsoft.com/en-us/windows/security/threat-malware-protection/smart-app-control-frequently-asked-questions)
- [Windows セキュリティ アプリの「アプリとブラウザー コントロール」（App & browser control in the Windows Security App）](https://support.microsoft.com/en-us/windows/security/windows-security/app-browser-control-in-the-windows-security-app)

## Android 版（試験段階・検証用）

Android は ousiass-license の対象外です（ライセンスの画面も、アプリ内の更新確認もありません。フォローアップ）。GitHub の nightly（prerelease）から手で入れます。Releases の nightly の `nefos-inbox-<タグ>-android-arm64.apk`（arm64 の実機向け。`SHA256SUMS.txt` でハッシュを確認できます）を Android 12（API 31）以上の端末へ入れて試せます。Google Play では配布していません。OAuth クライアントは [Android で使う場合の OAuth クライアント](#android-で使う場合の-oauth-クライアント)を参照してください。

1. 端末の設定で、APK を開くアプリ（ブラウザ・ファイル）に「不明なアプリのインストール」を許可し、APK をインストールします。Play プロテクトの警告が出ることがあります。
2. 起動して、Windows 版と同じように OAuth クライアントの登録・アカウントの追加をします。

**警告が出る前提です（意図した状態です）。** Google Play では配布していないので、Play プロテクトの警告が出ることがあります。この APK は、リポジトリの管理者が保管する**固定の署名鍵**で署名していて、どの版も署名証明書が同じです。そのため:

- **新しい版は、入っている版の上に上書きインストールできます**。アカウント・設定・下書きは残ります。新しい APK を開いて「更新」を選ぶか、PC に接続した端末なら `adb install -r nefos-inbox-<タグ>-android-arm64.apk` を実行します。
- **固定の鍵に切り替えた最初の版だけは、上書きできません。** それより前の APK は、版ごとに作る使い捨ての鍵で署名していたため、入れようとすると「アプリがインストールされていません」「競合するパッケージ」などで失敗します。この切り替えのときだけ、いったんアンインストールして入れ直します。**アプリのデータ（アカウント・設定・下書き）は消えます**。PC に接続した端末なら `adb uninstall jp.ousias.hitomado` の後に `adb install nefos-inbox-<タグ>-android-arm64.apk`、端末だけなら「設定 → アプリ → Nefos Inbox → アンインストール」の後に新しい APK を入れます。次の版からは上書きで更新できます。
- アプリ内の更新確認はありません（新しい APK は Releases の nightly から手で入れてください）。
- エミュレーター（x86_64）向けの APK は添付していません。

## macOS 版（Apple シリコン）

macOS 12 以上の Apple シリコン（arm64）に対応します。Intel Mac（darwin/amd64）向けは作りません。Releases の nightly の `nefos-inbox-<タグ>-macos-arm64.zip` をダウンロードし、`SHA256SUMS.txt` でハッシュを確認します（`shasum -a 256 nefos-inbox-<タグ>-macos-arm64.zip`）。zip を開くと `Nefos Inbox.app` ができるので、`/Applications` などへ置いて起動します。この `.app` は **Apple の Developer ID で署名し、公証（notarization）と staple を済ませています**。Gatekeeper の「開発元を検証できません」の警告や、右クリック →「開く」・`xattr` での検疫属性の削除は要りません（ダウンロードしたアプリとしての初回起動の確認は出ることがあります）。正式版は ousiass-license で配り、アプリ内の「今すぐ更新」で `.app` を差し替えて入れ替えます（設定の「ライセンス」タブ。zip を手で置き換える必要はありません。置き場所に書き込めないとき〔管理者権限が要る `/Applications` など〕は入れ替えず、元の版のまま使えます）。

nightly の署名・公証に使う値（GitHub の Environment `release` の Secret・Variable。名前は [非機能要件 NF-D08](docs/requirements/non-functional.md)、作り方・置き場所は [docs/environment/setup.md](docs/environment/setup.md)）が足りないときは、Mac のビルドは**失敗**します（署名のない・ad-hoc 署名の成果物を黙って出しません）。

ダウンロード元が [公式の Releases](https://github.com/ousiassllc/nefos-inbox/releases) であることと、ハッシュが一致することを確認してから実行してください。データは `~/Library/Application Support/Nefos Inbox/`、資格情報はキーチェーン（サービス名 `Hitomado`）に保存します。実機での動作確認は限定的です。


## OAuth クライアントの作り方

Nefos Inbox は Gmail API を使うため、Google Cloud で OAuth クライアント（種類: **デスクトップ アプリ**）を作成し、その Client ID と Client Secret を設定画面に登録します。アカウント（会社）ごとに別のクライアントを使うこともできます。

1. [Google Cloud Console](https://console.cloud.google.com/) でプロジェクトを作成（または既存のものを選択）します。
2. **API とサービス → ライブラリ** で **Gmail API** を有効にします。
3. **API とサービス → OAuth 同意画面** を設定します。
   - ユーザーの種類: 個人の Gmail や他社のアカウントも使うなら **外部**、同じ Workspace 組織のアカウントだけなら **内部**。
   - アプリ名・サポートメール・連絡先メールを入力します。
   - スコープに `https://www.googleapis.com/auth/gmail.modify` を追加します（`openid`・`email`・`profile` は自動で含まれます）。
4. **認証情報 → 認証情報を作成 → OAuth クライアント ID** を選び、アプリケーションの種類に **デスクトップ アプリ** を指定して作成します。
5. 表示された **クライアント ID** と **クライアント シークレット** を、Nefos Inbox の設定 → OAuth クライアントに名前を付けて登録します。
6. 設定 → アカウントの追加で、登録した OAuth クライアントを選び、ブラウザで Google の認可を完了します。

### Android で使う場合の OAuth クライアント

Android 版（試験段階。[docs/environment/android.md](docs/environment/android.md)）も、上の手順で作る**「デスクトップ アプリ」種別のクライアントをそのまま使います**。Windows 版と同じ Client ID／Client Secret を、Android の設定 → OAuth クライアントにも登録してください。

- **「Android」種別のクライアントは作らないでください**。Android 版は認可コードを 127.0.0.1 の一時ポートで受け取ります。Google は、この方式を Android 種別のクライアントでは認めておらず（[ループバック移行ガイド](https://developers.google.com/identity/protocols/oauth2/resources/loopback-migration)）、カスタム URI スキームも Android では使えません（[OAuth 2.0 for Desktop apps](https://developers.google.com/identity/protocols/oauth2/native-app)。いずれも 2026-11-03 に確認）。デスクトップ アプリ種別のループバックは引き続きサポートされています。
- **パッケージ名（`jp.ousias.hitomado`）と署名鍵の SHA-1 は、Google Cloud に登録しません**（Android 種別だけが要るものです）。したがって、デバッグ鍵で入れた APK でも、自分で署名した release 鍵の APK でも、同じクライアントで認可できます。署名が違う APK へ入れ替えるときに要るのは、`adb uninstall jp.ousias.hitomado`（アプリのデータも消えます）だけです。
- 同意画面が **外部かつ「テスト」** のときは、**Google Auth Platform → 対象（Audience）→ テストユーザー**に、Android で追加する Gmail アドレスを登録してください（登録していないアドレスは認可できません）。「テスト」のままだと 7 日でトークンが失効する点は次のとおりです。
- 認可はブラウザで行います。同意したあと、ブラウザの完了ページに出る「Nefos Inbox に戻る」ボタンをタップして、アプリに戻ってください（自動で戻る場合もありますが、保証はありません。戻らないときはアプリ切替で戻れます。ブラウザに出したまま長く待つと、端末によっては通信が止められてログインに失敗することがあります）。ブラウザに出ている間にアプリが終了してしまったときは、アプリに「ログインの途中でアプリが終了したため、完了できませんでした」と出るので、もう一度アカウントの追加からやり直してください。
- 実機・本物の Google アカウントでの動作確認はまだです（確認の手順は [docs/environment/android.md §14.6](docs/environment/android.md#146-実機で確認する手順未確認)）。

### 重要: 「テスト」のままだと 7 日でトークンが失効します

OAuth 同意画面の公開ステータスが **外部かつ「テスト」** のままだと、**リフレッシュトークンが 7 日で失効**し、そのたびにアカウントが「要再接続」になります。次のいずれかで回避してください。

- **「本番環境」に切り替える**（OAuth 同意画面 → アプリを公開）。審査を受けない「未確認のアプリ」のまま使えます。100 ユーザーの上限は個人利用では問題になりません。
- **Workspace の「内部」アプリ**にする（その組織のアカウントだけで使う場合）。ただし他社のアカウントには使えないため、会社ごとに別の OAuth クライアントを作って登録します。

### 「このアプリは Google で確認されていません」と出たら

本番環境で未確認のアプリを使うと、認可時に警告が出ます。自分で作ったクライアントなので、**「詳細」→「（アプリ名）に移動（安全でない）」** を選んで続行してください。

### Workspace の管理者がアクセスを制限している場合

組織の管理者が外部アプリのアクセスを制限していると認可できません。管理者に、Google Workspace 管理コンソールの **セキュリティ → API の制御** で、この OAuth クライアントを許可してもらってください。

## データの保存とセキュリティ

- リフレッシュトークン・Client Secret・AI の API キー・ChatGPT ログインのトークンは **Windows 資格情報マネージャー**に保存します。ファイル・ログに平文では残りません。
- ローカル DB（`%APPDATA%\Nefos Inbox\hitomado.db`）には、**メール本文・添付は保存しません**。保存するのは差出人・件名・日時・スニペット・ラベル・同期状態・宛先候補のみです。件名とスニペットは暗号化されないため、**BitLocker などのディスク暗号化の利用を推奨**します。
- 保存した添付ファイルには Windows の Mark-of-the-Web（`Zone.Identifier` の `ZoneId=3`）を付けます。開くときに SmartScreen／保護ビューが働きます（FAT/exFAT など代替データストリーム非対応のボリュームでは付かず、保存自体は成功します）。
- ライセンスのキーとリースは、アプリのデータ領域とは別のファイル（`os.UserConfigDir()` の下の `ousiass/nefos-inbox/license.json`。権限 0600）にだけ保存します（DB・ログ・資格情報マネージャーには置きません。画面にはマスクした形でしか出しません）。更新ファイルは大きさ・SHA-256・Ed25519 署名の検証に通るまで開かず、実行しません。
- ログ（`%APPDATA%\Nefos Inbox\logs\`）にトークン・パスワード・OAuth 情報・本文・件名・宛先は出力しません（書き込む前に伏せます）。設定 → ログ から、フォルダを開く・書き出すことができます。形式・保持期間は [docs/mcp.md](docs/mcp.md#ログ) にあります。
- ChatGPT のプランでのログイン（Sign in with ChatGPT）は OpenAI の公式画面（システムブラウザ）で行い、Nefos Inbox はパスワードもセッション Cookie も受け取りません。Codex CLI など他アプリの認証情報は読みません。Nefos Inbox は OpenAI の公式アプリではありません。使った分は ChatGPT の設定の使用状況（https://chatgpt.com/settings/usage）で確認でき、連携はそこから解除できます。
- MCP サーバーは既定でオフです。オンにしても、アプリが作るトークン（Bearer）が無い接続は拒否します。既定は `127.0.0.1` のみで待ち受け、別のアドレス（tailnet など）は設定で明示的に許可したときだけです。トークンは Windows 資格情報マネージャーに保存し、再発行・無効化できます。MCP には送信の機能が無く、下書きは必ずあなたがアプリで確認して送ります。
- アプリが行う外部通信先は次の 7 種類だけです。公開者のサーバーへは、ライセンス基盤 ousiass-license（下記）を除いて通信しません。テレメトリもありません。
  - Google OAuth（`accounts.google.com`／`oauth2.googleapis.com`／`openidconnect.googleapis.com`。認可・トークン更新・アドレス取得）
  - Gmail（`gmail.googleapis.com`。メールの取得・操作・送信）
  - AI プロバイダ（設定したもの。「AI で下書き」「AI で要約」や質問の送信を押したときだけ、スレッドの内容〔下書きは本文の一部・表示名・署名、要約・質問は全メッセージの本文など〕を送信）
  - ChatGPT のログイン（`auth.openai.com`。設定で「ChatGPT プラン」を選んでログインしたときだけ。認可・トークン更新・失効）。ChatGPT プランで下書きを作るときの送信先は `api.openai.com` です
  - TypeSafe AI（`api.typesafe.ai`。「機能ごとに使う AI」の Inbox Zero に TypeSafe AI を選んだときの、「Inbox Zero」ボタンを押したときだけ。スレッドごとに、最新のメッセージの差出人・件名・メールの形の手がかり（パートの種類・添付の種類と拡張子）・本文の先頭約 500 文字を送信します。初回に同意が必要で、同意前は送りません。広告・カレンダー・通知・ニュースレターがすべてオフ〔返信済みだけ〕のときは通信しません。TypeSafe AI 以外を選んだときは、上の AI プロバイダへ同じ内容を送ります）
  - ousiass-license（`license.ousiass.com`。ライセンスの有効化・確認と、正式版の更新の確認・ダウンロード〔Ousiass の R2 の署名付き URL〕・結果の報告。送るのはライセンスキー・製品 ID・端末 ID・端末名・OS・arch・版・更新の結果だけで、メールの内容は送りません。更新の確認は設定でオフにできます。Android 版は通信しません）
  - ローカルAI（Ollama。Windows 版のみ。設定で「Ollama を導入」「取得」を押したときだけ）: Ollama 本体を `github.com`（と配信元の `*.githubusercontent.com`）からダウンロードし、モデルは Nefos Inbox が起動した Ollama が `registry.ollama.ai` から取得します。Ollama がそれ以外に `ollama.com` へ通信するかは確認できていません（クラウド機能は無効にして起動します）。「すでに動いているサーバーにつなぐ」を選んだときは、あなたが指定した Base URL へ生成の内容を送ります（`localhost` など PC 内のサーバーなら PC の外へは出ません）
- 例外: メールのリモート画像は既定でブロックします。メッセージごとに「画像を表示」を押したときだけ、そのメールが参照する画像を WebView が直接取得します（取得先はメールの送信者が指定したホストです）。

## AI 返信下書きの設定

設定 → **AI** で、プロバイダとモデルを選びます。

- **Anthropic／OpenAI 互換**: API キーを登録します（Windows 資格情報マネージャーに保存し、画面には再表示しません）。OpenAI 互換のサービスでは Base URL も指定できます。
- **ChatGPT プラン**: プロバイダで「ChatGPT プラン」を選び、「Continue with ChatGPT」でログインします（ChatGPT Plus／Pro が対象です。Business などほかのプランは公式ドキュメントで確認できていません）。API キーは要りません。複数の ChatGPT アカウントを登録でき（同じメールアドレスでも別の登録）、設定画面の一覧から使うアカウントを選んで切り替えられます。ログアウトは選んだアカウントだけに行い、そのトークンを削除して OpenAI 側の連携も失効させます（ほかのアカウントのトークンと登録は残ります）。
- **Inbox Zero**: 設定 → AI の「機能ごとに使う AI」で、Inbox Zero に使う AI を選びます（TypeSafe AI〔Jev。「AI のつなぎ先」で API キーを登録。返信下書きのプロバイダにはなりません〕・OpenAI 互換・Anthropic・ChatGPT プランのどれでも可）。同じタブで、Inbox Zero が「不要」とみなす理由（広告・宣伝／通知だけのメール／未読のニュースレター／返信済みのメール／カレンダーの招待・通知）をオン・オフできます（既定はすべてオン）。返信済み（スレッドの最後のメールが自分の送信）だけは端末内で判定し、AI は使いません（カレンダーの招待・通知も選んだ AI が判定します）。ボタンを押すと、いまのタブに読み込まれているメールの先頭 100 件までを調べ、候補を一覧で出します。チェックを確認して「アーカイブする」を押したときだけアーカイブし、「元に戻す」もできます。広告・カレンダー・通知・ニュースレターの判定を使うときは、初めて使うときに、件名・差出人・メールの形の手がかり（パートの種類・添付の種類と拡張子）・本文の先頭約 500 文字が選んだ AI へ送信されることへの同意を取ります。
- **モデル**: 送信先への同意のあと、API キーの登録・変更、Base URL の変更、ログインのあと、および「一覧を更新」で、使えるモデルを取得して選べます（自動の定期取得はしません）。一覧が取れない（ローカルの LLM など Models API が無い、通信できない、権限がない）ときは、理由を表示して手入力に切り替わります。
- 送信先（プロバイダと URL）は設定画面に常に表示します。初めて使うときに、スレッドの内容が送信されることへの同意を取ります（プロバイダと送信先ごと）。

## ローカルAI（Ollama・Windows のみ）

メールの内容を PC の外へ出さずに、下書き・要約・質問・Inbox Zero の判定を作れます。設定 → AI の「AI のつなぎ先」に出る「ローカルAI（Ollama）」から設定します（Android 版・macOS 版には出ません）。API キーは要りません。

- **このアプリが用意する Ollama（おすすめ）**: 「Ollama を導入」を押したときだけ、Ollama（バージョン 0.40.17。MIT ライセンス。約 1.6 GB）を GitHub の公式リリース（`github.com/ollama/ollama`）からダウンロードします。ダウンロードしたファイルは、大きさと SHA-256 を埋め込みの値と照合し、合わなければ使わずに捨てます。導入後、「取得」を押したときだけモデルを取得します。この間、メールの内容はこの PC の外へ出ません（Ollama は `127.0.0.1` の PC 内だけで待ち受け、AI を使うときに起動して、最後に使ってから 10 分・アプリの終了・「停止」で止まります）。
- **モデル**（Gemma 4。Apache-2.0 ライセンス。取得の合計の目安。2026-11-24 の確認値で、更新で変わることがあります）: Gemma 4 E2B 約 4.6 GB（軽い。メモリ 8 GB の PC 向け）／Gemma 4 E4B 約 6.6 GB（標準。おすすめ）／Gemma 4 12B 約 8.0 GB（高品質。メモリ 16 GB 以上・GPU 推奨）。自由な名前のモデルは取得できません。
- **保存場所と空き容量**: `%LOCALAPPDATA%\Nefos Inbox\localai\ollama\`（Ollama 本体は展開後に約 2.3 GB。モデルは上のとおり）。導入・取得の前に空き容量を確認し、足りなければ始めません。Ollama 自身も `%USERPROFILE%\.ollama\` に鍵ファイルを作ります。
- **すでに動いているサーバーにつなぐ**: すでに動かしている Ollama（`http://localhost:11434/v1`）や LM Studio（`http://localhost:1234/v1`）などの Base URL を指定できます（API キーは必要なときだけ任意で登録）。`localhost` などこの PC のサーバーなら同意は求めません。ほかのホスト（`https`）を指定したときは、そこへメールの内容が送られるため、OpenAI 互換と同じく送信先への同意を取ります。
- **使えない PC**: Windows 10 22H2（build 19045）より古い、ARM64 の Windows（x64 エミュレーションで動いていても）、物理メモリ 7 GiB 未満（8 GB の PC は、予約領域のため 8 GiB を下回って報告されるので、7 GiB を境にします）の PC では、理由を表示して導入できません。その場合は「すでに動いているサーバーにつなぐ」か、ChatGPT プラン・Anthropic・OpenAI 互換のクラウドの AI を使ってください。
- **遅いことがあります**: ローカルAIの生成は数分かかることがあります（タイムアウトは 5 分）。「AI で下書き」などのボタンを押したときだけ生成し、送信は必ずあなたが行います。
- **削除**: 設定 → AI → ローカルAI の「ローカルAIを削除」で、導入した Ollama とモデルをすべて消します（`%USERPROFILE%\.ollama\` の鍵ファイルは消しません）。
- **未確認**: Windows の実機での導入・起動・停止（Job Object による終了を含む）は、まだ確認できていません（動作確認は Linux 上の Ollama v0.40.17 で行いました）。

## MCP でつなぐ

1. 設定 → **MCP** で有効にし（既定はオフ）、「トークンを発行」を押します（値は 1 回だけ表示されます）。
2. MCP クライアントに接続先 URL（既定 `http://127.0.0.1:47650/mcp`、Streamable HTTP）と `Authorization: Bearer <トークン>` を設定します。

使えるのは、状態・ログ・アカウント・スレッド（一覧・検索・取得）の読み取りと、返信の下書き作成です。送信はできません。設定・ツール・ログの中身の詳細は [docs/mcp.md](docs/mcp.md) を見てください。

## キーボードショートカット

入力欄にフォーカスがあるとき、およびダイアログ表示中は無効です。

| キー | 動作 |
|------|------|
| `j` / `k` | 次／前のスレッド |
| `Enter` / `o` | スレッドを開く |
| `e` | アーカイブ |
| `#` | ゴミ箱へ移動 |
| `Shift+i` / `Shift+u` | 既読／未読にする |
| `r` / `a` / `f` | 返信／全員に返信／転送 |
| `c` | 新規作成 |
| `/` | 検索 |
| `g` → `i` | 受信箱へ |
| `Esc` | 閉じる／検索をクリア |
| `Ctrl+Enter` | エディタ内で送信（既定は確認ダイアログを開く。設定「送信前に確認画面を出す」がオフで警告が無いときは、そのまま送信する） |

## 開発

必要なもの: Go 1.26 系、[bun](https://bun.sh)（`npm`／`yarn`／`pnpm` は使いません）、`wails3`（v3.1.0）、`sqlc`、`golangci-lint`、`task`、`lefthook`。設定ファイルと各ツールの方針は [docs/environment/setup.md](docs/environment/setup.md) にあります。

```bash
bun install --cwd frontend      # フロントの依存
go mod download                 # Go の依存
lefthook install                # Git Hooks
task generate                   # sqlc とバインディングを生成
task dev                        # 開発サーバー（wails3 dev）
task check                      # CI と同等の検査（生成物の差分なし＋lint＋test）
```

- 動作保証の対象は Windows です（macOS は Apple シリコンで公証済みですが実機での確認は限定的、Android は試験段階の検証用の配布です）。Linux では Go の単体テスト・フロントのテスト・lint を実行できますが、アプリ本体の実行確認は Windows で行ってください。Linux で Go をビルド・テストするときは GTK を使わない `CGO_ENABLED=0 go test -tags purego ./...` を使います。
- `task dev`・`task build`（`VERSION` なし）の版は `0.0.0` です（`task package VERSION=X.Y.Z` で渡した値だけが配布物の版になります）。`0.0.0` の dev・ローカルビルドと nightly は、更新の確認をしません（設定画面にも新しい版は出ません。ライセンスの有効化・確認は動きます）。
- **Android 版のビルド**（APK／AAB。`task android:package ARCH=arm64 VERSION=X.Y.Z` で `bin/nefos-inbox.apk`、`task android:install` で実機へ）の手順・署名・版番号は [docs/environment/android.md](docs/environment/android.md) にあります。まだ試験段階で、Google Play では配布していません（Releases の nightly の APK は検証用です。ousiass-license の対象外）。
- 仕様書は [docs/overview.md](docs/overview.md) のドキュメントマップから辿れます。
- マージは squash／rebase せず、マージコミット方式です。コミットには `git commit -s`（Signed-off-by）を付けます。
- リリースは 2 本立てです（詳細は [docs/requirements/non-functional.md の NF-D01・NF-D06〜D08](docs/requirements/non-functional.md)、仕組みは [docs/environment/setup.md §4](docs/environment/setup.md)）。
  - **nightly**: `main` の CI が通るたびに、GitHub Actions が `vX.Y.Z-nightly.YYYYMMDD`（同じ日の 2 回目以降は `.2`・`.3`。`X.Y.Z` は既存の正式版タグ〔`vX.Y.Z`。v0.1.58 まで〕の最大の patch に 1 を足したもの）の prerelease を Releases に出します。Windows のインストーラー（`nefos-inbox-<タグ>-windows-amd64-setup.exe`）・Android の APK（`nefos-inbox-<タグ>-android-arm64.apk`）・macOS（arm64 のみ。署名・公証・staple 済みの .app の zip `nefos-inbox-<タグ>-macos-arm64.zip`）・`NOTICE`・`SHA256SUMS.txt` を添付します。ousiass-license には登録せず、nightly を入れた人は自動では更新されません。Windows は署名なし（フォローアップ）、Android は固定鍵の署名（Google Play の署名ではありません）です。旧名 `hitomado-*-setup.exe` の添付は外しました。どれか 1 つのビルドが失敗したら Release は作りません。Mac の署名・公証の値が足りないときは Mac のジョブが失敗します（Windows・Android の nightly は出ます）。
  - **正式版**（`vX.Y.Z`）: タグ `vX.Y.Z` の push か Run workflow のときだけ作ります。Windows〔windows/amd64〕と macOS〔darwin/arm64〕を更新用の Ed25519 鍵で署名し、R2 に置いて、ousiass-license に登録します（staging → production の順に同じ実行の中で。GitHub の Release は作りません）。Secret・Variable・Environment の名前は [docs/environment/setup.md](docs/environment/setup.md) の該当節にあります。値が足りないときはスキップせず失敗します。Android は対象外です。
  - Android の固定鍵は管理者が GitHub Secrets（`ANDROID_KEYSTORE_BASE64`・`ANDROID_KEYSTORE_PASSWORD`・`ANDROID_KEY_ALIAS`・`ANDROID_KEY_PASSWORD`）に登録します（鍵の作り方・登録の手順・控えは [docs/environment/android.md §4.1](docs/environment/android.md#41-リリースの固定鍵github-secrets310)）。Secrets が無いと、使い捨ての鍵では公開せず nightly の Android のビルドが失敗します。PR の CI（フォークを含む）は Secrets を使わず、使い捨ての鍵でビルドします。
  - 手元でインストーラーを作るときは、Windows で [NSIS](https://nsis.sourceforge.io/)（`makensis`）を入れて `task package VERSION=X.Y.Z` を実行します（`bin/` に出力）。macOS の `.app`・zip は、macOS 上で `task package VERSION=X.Y.Z`（Apple Silicon の arm64）で `bin/` に作れます（署名・公証の値を渡さない手元のビルドは、公証をしない ad-hoc 署名になります）。
