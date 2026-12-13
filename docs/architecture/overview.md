# アーキテクチャ設計

> 関連: [プロジェクト概要](../overview.md) / [機能要件](../requirements/functional.md) / [非機能要件](../requirements/non-functional.md) / [ER](er.md) / [バインディング仕様](../api/endpoints.md) / [コンポーネント設計](../components/overview.md)

## 1. 設計方針

- **サーバーレス**: 公開者のサーバーを持たない。すべての通信は利用者の PC から Google／AI プロバイダ（返信下書き・要約・質問）／Inbox Zero に選んだ AI（TypeSafe AI など）／GitHub API へ直接行う
- **薄いフロント・厚い Go**: 認証・同期・MIME 生成・送信元の強制など、安全性に関わる処理はすべて Go 側に置く。フロントエンドは表示と入力に専念し、外部へ直接通信しない（CSP で禁止）
- **送信元の強制は Go 側が最終防衛線**: UI の制御を迂回しても、返信・転送の送信元は受信アカウント以外にならない
- **アカウント単位の隔離**: 同期・レート制限・エラー状態はアカウントごとに独立させる
- **機密はローカルに平文で残さない**: 秘密情報は OS 資格情報ストア、メール本文・添付はディスクに保存しない

## 2. 技術選定

| 領域 | 採用 | 理由 |
|------|------|------|
| デスクトップ基盤 | **Wails v3**（v3.1.0。版は `go.mod` で固定） | システムトレイ・ネイティブ通知（クリック応答つき）・単一インスタンス制御を標準 API で扱える（F-10）。Go バインディングの TypeScript 自動生成（`wails3 generate bindings`） |
| バックエンド言語 | Go | Gmail API 公式クライアント・単一バイナリ配布 |
| メール API | Gmail API（`google.golang.org/api/gmail/v1`） | `history` による差分同期、`threads`／`drafts`／`messages.send` を使う。IMAP は採用しない（OAuth スコープが粗く、スレッド・ラベル・下書きの対応が弱い） |
| OAuth | `golang.org/x/oauth2`＋Google エンドポイント（PKCE・ループバック） | NF-S03 |
| 資格情報ストア | `github.com/zalando/go-keyring`（Windows 資格情報マネージャー）、Android は EncryptedSharedPreferences（`androidx.security:security-crypto` 1.1.0。[Android ビルド §11](../environment/android.md#11-資格情報の保管84)） | NF-S01 |
| ローカル DB | SQLite（`modernc.org/sqlite`、純 Go・CGO なし） | Windows でのビルドが容易（C コンパイラ不要） |
| クエリ生成・マイグレーション | **sqlc**（型安全なクエリ生成）＋ **goose**（SQL マイグレーションを `embed`） | |
| MIME 構築 | `github.com/jhillyerd/enmime`（Builder） | `multipart/alternative`・添付・`In-Reply-To`／`References` |
| レート制限 | `golang.org/x/time/rate` | アカウントごとのクォータ制御（NF 同期） |
| ログ | 標準 `log/slog`（JSON Lines）＋ `lumberjack` によるローテーション。書き込み前に秘密・メール内容を伏せる Handler を通す | NF-S10 |
| MCP | 公式 Go SDK `github.com/modelcontextprotocol/go-sdk`（Streamable HTTP）。既定オフ・Bearer トークン必須・送信ツールなし | NF-S13〜NF-S15、[docs/mcp.md](../mcp.md) |
| AI | 自前の薄い `Provider` インターフェース。Anthropic・OpenAI 互換（Chat Completions）・ChatGPT プラン（Responses API）の 3 実装と、モデル一覧の取得（`ListModels`）。Inbox Zero の判定だけは別の `ai.Classifier`（文章は書かない。TypeSafe AI〔Jev〕の `POST /v1/systemone` の choice 質問＝`internal/ai/jev.go` と、チャット系の 3 プロバイダに選択肢と確信度の JSON を返させる `internal/ai/chatclassifier.go`）で、`Provider` の実装には加えない | NF §12、NF §2 |
| ChatGPT ログイン | `internal/siwc`（Sign in with ChatGPT の OSS 向けフロー。動的登録・PKCE・ID トークンの検証は `github.com/coreos/go-oidc/v3`） | NF §2、[API §6.2](../api/endpoints.md#62-chatgpt-プランsign-in-with-chatgpt) |
| フロントエンド | **Vue 3＋TypeScript**（Composition API／`<script setup>`）、Vite、Pinia | |
| リッチテキスト | Tiptap（ProseMirror）。太字・リンク・箇条書き | F-11 |
| 仮想スクロール | `@tanstack/vue-virtual` | NF-P04 |
| サニタイズ | DOMPurify＋`sandbox` iframe（`srcdoc`、`allow-same-origin` のみ・スクリプト不可） | NF-S04 |
| テスト | Go: 標準 `testing`／`testify`。フロント: **`bun test`**（DOM は happy-dom、コンポーネントは Vue Test Utils。`.vue` の読み込みは `frontend/bunfig.toml` の preload で行い、`bun test` で SFC を import できる。検証結果は [環境構築 §5.3](../environment/setup.md)） | NF §10 |
| ライセンス・更新 | `github.com/ousiassllc/license-go`（ousiass-license の SDK。有効化・確認・更新の確認・ダウンロードと検証・結果の報告。版は `go.mod` で固定。今はタグが無いためコミット指定〔`AppVersion` が `X.Y.Z` で更新用の公開鍵が 0 本のとき `New` がエラーになる修正を含む〕で、タグが出たらタグに差し替える）を `internal/licensing` で包む。SDK の型は外へ出さない | F-16・F-20、NF-D03・NF-S17・NF-S18。§5.1・§5.2 |
| CI／配布 | GitHub Actions（Windows・macOS ランナーでビルド）、GitHub Releases（nightly の prerelease）、Cloudflare R2・ousiass-license（正式版） | NF-D01〜D08 |

> 補足: Wails v3 の API は公式ドキュメント（v3.wails.io）を一次情報とし、バージョンは `go.mod` で固定している。

## 3. システム構成

```mermaid
graph TD
  subgraph PC[利用者の Windows PC]
    subgraph FE[WebView2 内のフロントエンド Vue]
      V[画面・ストア Pinia]
    end
    subgraph BE[Go バックエンド（単一プロセス）]
      SV[サービス層<br/>Wails バインディング]
      DM[ドメイン層<br/>返信規則・MIME・送信元ポリシー]
      SY[同期スケジューラ]
      INF[インフラ層<br/>Gmail / OAuth / Store / Secrets / AI / Notify / Update]
    end
    DB[(SQLite<br/>メタデータ・スニペット)]
    KS[(Windows 資格情報<br/>マネージャー)]
    TR[システムトレイ・トースト通知]
  end
  V <-->|バインディング呼出し・イベント| SV
  SV --> DM
  SV --> INF
  SY --> INF
  SY --> DM
  INF --> DB
  INF --> KS
  INF --> TR
  INF <-->|HTTPS| GG[Google OAuth / Gmail API]
  INF <-->|HTTPS| AI[AI プロバイダ 利用者のキー／ChatGPT プラン]
  INF <-->|HTTPS| OA[auth.openai.com ChatGPT ログイン]
  INF <-->|HTTPS| TS[api.typesafe.ai TypeSafe AI Jev を選んだときの Inbox Zero の判定]
  INF <-->|HTTPS| OL[ousiass-license ライセンスの確認・アプリの更新 license.ousiass.com]
```

## 4. レイヤー構造

| レイヤー | 責務 | 依存してよい先 |
|----------|------|----------------|
| **UI**（`frontend/`） | 表示・入力・フォーカス・ショートカット。ビジネス判断をしない | バインディング（生成された TS クライアント）のみ |
| **サービス層**（`internal/app`） | Wails に公開するバインディング。入力検証・DTO 変換・ドメインとインフラの調停 | ドメイン層、インフラ層（インターフェース越し） |
| **ドメイン層**（`internal/domain`） | 返信宛先の決定、送信元ポリシー、署名挿入、引用生成、MIME 組立の入力モデル。**I/O を持たない純粋なロジック** | なし（標準ライブラリのみ） |
| **同期層**（`internal/sync`） | アカウント別スケジューラ、`history` 差分の適用、リセット同期、新着検出 | ドメイン層、インフラ層 |
| **インフラ層**（`internal/gmail`／`oauth`／`store`／`secrets`／`ai`／`notify`／`licensing`／`update`／`platform`） | 外部との I/O。すべてインターフェースで抽象化し、テストではフェイクを注入する。`platform` は Wails の機能（ウィンドウ・トレイ・通知・ダイアログ・イベント発行）への接続層で、`notify` などのインターフェースの Wails 実装を持つ | 標準ライブラリ、外部ライブラリ |

横断のパッケージ: `internal/events`（Go からフロントへ発行するイベントの名前とペイロード）、`internal/clock`（時刻の注入）、`internal/logging`（ログ出力の組み立て。機密を出さない）。いずれもレイヤーには属さず、各層から使う。

### ディレクトリ構成（目安）

```
nefos-inbox/
├─ main.go                 # エントリポイント（run() を呼び、失敗時は致命的エラーを表示して終了）
├─ run.go                  # composition root（Wails アプリ作成・単一インスタンス・依存の組み立て・サービス登録・トレイ生成。機能の有無は capability に従う）
├─ runguard.go ほか        # run() の二重実行の防止（runguard）・多重起動の防止（singleinstance）・ウィンドウ状態の保存復元（windowstate）・バインディングの登録（services_binding）
├─ datadir_*.go、notifsvc_*.go、oauthtracker_*.go、headless_android.go  # OS ごとの差（ビルドタグ android／!android。データの保存先・通知サービス・認可の追跡・Android のヘッドレス同期の JNI 入口）
├─ internal/
│  ├─ app/                 # バインディング（サービス層）。更新の協調は `updatecore`、ライセンスの有効化・状態・24 時間ごとの確認と `LicenseService` は `licensecore`
│  ├─ domain/              # 純粋ロジック（reply, quote, signature, senderpolicy, confirm, contacts, palette, textconv, model）
│  ├─ sync/                # 同期スケジューラ
│  ├─ gmail/               # Gmail クライアント（interface＋実装）
│  ├─ oauth/               # ループバック＋PKCE フロー
│  ├─ store/               # sqlc 生成コード・クエリ・goose マイグレーション
│  ├─ secrets/             # 資格情報ストア（interface＋keyring 実装）
│  ├─ ai/                  # Provider interface と 4 実装（anthropic、openai 互換、chatgpt＝Responses API、local＝ローカルAI〔OpenAI 互換の Chat Completions。API キー任意・タイムアウト長め。#458〕）、モデル一覧、エフォート、Classifier（jev.go＝TypeSafe AI、chatclassifier.go＝チャット系。Inbox Zero の判定）
│  ├─ localai/             # ローカルAI（Ollama。Windows のみ。#458）の管理（固定版の導入・起動と停止・モデルの取得・使えない PC の判定。`Manager.Acquire`）。生成は ai/ が行う
│  ├─ siwc/                # Sign in with ChatGPT（動的登録・PKCE・トークンの保持と更新）
│  ├─ callbackpage/        # 認可（OAuth・Sign in with ChatGPT）の 127.0.0.1 待受が返す完了ページ
│  ├─ capability/          # OS ごとの機能の有無（Capabilities。Desktop／Android）
│  ├─ mcpserver/           # 内蔵 MCP サーバー（Streamable HTTP）
│  ├─ exportfile/          # 保存先を利用者に選ばせてファイルを書く処理の OS 非依存部分
│  ├─ headless/            # Wails に依存しない「1 回だけ同期して新着を返す」入口（Android の WorkManager 用）
│  ├─ androidbg/           # WorkManager の Worker（Java）から Go のヘッドレス同期を呼ぶ JNI の入口
│  ├─ asciijson/           # JNI に載せる ASCII だけの JSON の組み立て
│  ├─ notify/              # 新着通知・トレイバッジの Notifier インターフェース（Wails 実装は platform）
│  ├─ platform/            # Wails 接続層（メインウィンドウ・トレイ・トースト通知・ファイル／ブラウザのダイアログ・イベント発行・終了処理）
│  ├─ events/              # フロントへ発行するイベントの名前とペイロード
│  ├─ clock/               # 時刻の注入（System／Fake）
│  ├─ logging/             # ログ出力（slog＋ローテーション。機密を出さない）
│  ├─ licensing/           # ousiass-license への接続（license-go を包む。有効化・確認・更新の確認・ダウンロードと検証・結果の報告。接続先と鍵の表は `NEFOS_LICENSE_ENV` で切り替える。更新用の公開鍵の表は `updatekeys.go`）。SDK の型は外へ出さない
│  ├─ update/              # アプリの更新の入れ替え側（用意した更新ファイルの保持・入れ替えの指示・入れ替え前の記録 `pending.json`。Windows は NSIS のサイレント実行、macOS は .app の差し替え）。取得と検証は `licensing`（ousiass-license）が行う
│  ├─ synctest/            # 同期・サービスのテストで共有するフェイク（Gmail・Store・Notifier など。テスト専用）
│  └─ e2e/                 # Android の E2E 用のテスト用起動モード（ビルドタグ e2e のときだけ有効）
├─ frontend/               # Vue 3 + TS（src/components, src/stores, src/lib）
└─ docs/
```

## 5. 実行モデル

- **プロセス**: 単一プロセス。多重起動は Wails v3 の単一インスタンス機能で禁止し、2 つ目の起動は既存ウィンドウを前面に出す。**OS ごとの機能差**（Android では MCP サーバー・トレイ・多重起動の防止・ウィンドウ状態の保存復元を動かさず、ライセンス・アプリ内の更新は持たない（ousiass-license の対象外））は `internal/capability` の `Capabilities`（`run.go` が `capability.Current()` で決める。ビルドタグ `android`／`!android`）で表し、同じ値を `PlatformService.GetCapabilities` でフロントへ渡す（画面は OS 名ではなくこの値で出し分ける。[Android ビルド §10](../environment/android.md#10-android-で動かさない機能)）
- **ウィンドウ**: メインウィンドウ 1 つ。エディタはメインウィンドウ内のペイン（返信・転送はスレッド下部、新規作成は右ペイン全面）として表示する。独立ウィンドウは v0 では設けない
- **トレイ**: ウィンドウの × は非表示化（トレイへ格納）。トレイメニュー「開く」「終了」。「終了」でのみ同期スケジューラを停止してプロセスを終了する
- **同期**: アカウントごとに 1 ゴルーチン。`time.Ticker`（60 秒）＋手動更新シグナル。`context` でキャンセル可能。アカウント追加・削除に応じて起動・停止する
- **レート制限**: アカウントごとの `rate.Limiter`（クォータユニット単位）。429／5xx は指数バックオフ。ただし `messages.send`／`drafts.create` は二重実行を避けるため 5xx を再試行しない（429 は再試行する）
- **フロントへの通知**: Go から Wails のイベントを発行し、フロントはイベント受信時にバインディングを再呼び出しして再描画する（イベントに本文等の機密は載せない）

### 5.1 アプリの更新（ousiass-license 経由。NF-D03）

アプリの更新は ousiass-license 経由で行う（F-16）。実装は `internal/licensing`（確認・ダウンロードと検証・報告）・`internal/update`（用意した更新ファイルの保持・入れ替え）・`internal/app/updatecore`（設定・イベント・確認の周期・「今すぐ更新」の協調）。配るのは正式版だけで、nightly は GitHub Releases の prerelease として出し、ousiass-license には登録しない（NF-D01・NF-D07。作り方は §9）。

- **通信先**: `license.ousiass.com`（本番）・`license-staging.ousiass.com`（staging）。環境変数 `NEFOS_LICENSE_ENV`（空・`production`＝本番、`staging`＝staging、それ以外＝基盤を使えない）で接続先と鍵の表を切り替える。更新の確認は `POST /v1/updates/check`、ダウンロードは `POST /v1/updates/download`（R2 の署名付き URL〔GET のみ・期限 10 分〕を返す）、結果の報告は `POST /v1/updates/report`。GitHub（`api.github.com`・`github.com`）は更新には使わない。署名付き URL・キーはログ・エラー文面に残さない（NF-S10）
- **確認の周期**（仮決め D-13。実行はアプリ側の `updatecore.Loop`）: 起動時（`startup`）・手動（`manual`）・6 時間ごと（`periodic`）。設定で更新確認がオフならどの通信もしない。確認の失敗（通信できない・5xx・429 など）は「今は更新なし」として扱い、ライセンスの状態を変えず、アプリの利用も止めない。手動の確認のときだけ「更新を確認できませんでした」を画面に出す
- **対象**: 正式版（`X.Y.Z`）で、更新を入れられる OS（windows/amd64・darwin/arm64）かつ更新用の公開鍵が入っているビルドだけ。開発ビルド（`0.0.0`）・nightly（`X.Y.Z-nightly.YYYYMMDD`）は SDK が更新 API を呼ばない（ライセンスの有効化・確認は動く）。Linux は配らない。Android は ousiass-license の対象外で、更新の確認も画面も持たない。更新用の公開鍵の表が空のビルドは、リース用の鍵があればライセンスは動かし、更新だけ止める（「このビルドでは更新を確認できません」。仮決め。NF-D07）
- **ライセンスとの関係**: キーを保存していない（ライセンスを有効にしていない）と、更新の確認は SDK が断る（手動の確認は `VALIDATION`「ライセンスを有効にすると、更新を確認できます」。起動時・6 時間ごとは何も出さず「今は更新なし」）。更新 API のエラーでライセンスの状態は変えない
- **ダウンロードと検証**（SDK の `DownloadUpdate`）: 更新ファイルを `<データ領域>/updates/`（権限 0700）へ取得し、大きさ（`size`）・SHA-256・Ed25519 の署名（ousiass-license が定める `ousiass-update/v1` の 6 行。アプリに埋め込んだ更新用の公開鍵を `kid` で引く）を検証する。入れる版が今の版より新しいこと・ファイル名が単純なファイル名であることも確かめる。検証に合わないファイルは捨て、`verify_failed` を報告する（NF-S17）。起動時に、途中のダウンロードと、今の版以下の更新ファイルを `updates/` から消す
- **状態**（`update.Manager`）: 「ダウンロード中」「入れ替え待ち（検証済み）」「失敗」「なし」を持ち、変わるたびに `update:status` を発行する（§発行イベント）。新しい版が見つかったとき、`update:available` で帯とライセンスのタブに知らせる（リリースノート・大きさつき）。「自動アップデート」がオンなら、新しい版を**先にダウンロードして検証しておき**、「再起動して更新」ですぐ入れ替えられるようにする。オフなら「今すぐ更新」を押したときにダウンロードを始める。より新しい版が見つかれば古いファイルを消す。「あとで」は `skipped` を報告し、同じ版の帯は次の起動まで出さない
- **入れ替えのタイミング**: **自動では入れ替えず、強制もしない**。利用者が「今すぐ更新」か「再起動して更新」を押したときだけ入れ替える（以前の「次の終了時に自動で入れ替える」はやめた）
- **安全条件**: 送信（`Send`）・下書きの保存（`SaveDraft`）・下書きの削除（`DiscardCompose`）は、進行中を `deps.Busy`（カウンタ）に記録する。入れ替えを指示する関数（`Manager.RequestRestart`）は、注入された「いま安全か」（`Busy.Active() == false`）を見て、進行中なら `ErrBusy` を返して入れ替えない（`VALIDATION`）。入れ替えの直前に、保存済みのファイルの SHA-256 をもう一度照合し、一致しなければ破棄して入れ替えない
- **入れ替えの方法**: アプリが終了処理（同期・MCP・確認ループの停止、ウィンドウ状態の保存、未保存の下書きの保存）を済ませたあと、`Launcher` が入れ替えを始めてアプリは終了し、新しい版が起動する。入れ替えの直前に、前の版と入れる版を `<データ領域>/updates/pending.json`（0600）に残す
  - **Windows（windows/amd64）**: 実行中の `nefos-inbox.exe` は上書きできず、インストーラーは起動中だと終了コード 5 で中止する（[setup.md §4.3](../environment/setup.md#43-windows-インストーラー)）。そのため、NSIS インストーラーを**アプリから分離した子プロセス**（`DETACHED_PROCESS | CREATE_NEW_PROCESS_GROUP`・ウィンドウなし。親が終了しても生き続ける）として `/S /WAIT=60 /RELAUNCH` で起動する（昇格なし・利用者ごとのインストール先・従来どおり）。インストーラーが完了したあと、新しい版を起動する。Windows のコード署名は審査待ちで、署名なしのまま（NF-D02。フォローアップ）
  - **macOS（darwin/arm64）**: 更新ファイルの zip を展開し（`ditto`）、`codesign --verify --deep --strict` で確かめてから、今の .app を差し替える（APFS の `renamex_np` の `RENAME_SWAP`。できなければ 2 段階で入れ替え、失敗したら元に戻す）。差し替えたら `open -n` で新しい版を起動する（古いプロセスの終了を最大 30 秒待つ）。.app の置き場所に書き込めないとき（管理者権限が要る `/Applications` など）は入れ替えず、`install_failed` を報告する。更新ファイルの形式（dmg にしない zip）は仮決め
- **結果の報告**（`ReportUpdate`）: 「あとで」＝`skipped`、検証の不一致＝`verify_failed`、入れ替えに失敗＝`install_failed`。新しい版で起動できたら、次の起動で `pending.json` を読んで `installed` を報告し、記録を消す。入れ替えを始められなかったら（実行ファイルが無い・差し替えの失敗など）、アプリは終了せず、ログに残して `install_failed` を報告し、今の版のまま使い続ける。失敗しても元の版で起動できる。報告を送れなかった記録は残して次の起動でもう一度送り（キーを解除していて送れない記録は捨てる）、報告の失敗はアプリの利用に影響させない。起動時は、前の更新のファイルを `updates/` から消す（`pending.json` は残す）
- **旧名・旧い版との関係**: 旧名 `hitomado-*-setup.exe` の添付と、その名前変更（#402）のための互換は廃止した（GitHub Releases の確認と `SHA256SUMS.txt` との照合は更新から外れた）。旧い版（v0.1.58 以前。GitHub Releases で更新を確認していた）は ousiass-license に切り替わったあとの版へ追従できなくなるが、利用者は悠太さんご自身だけなので、移行・猶予は用意しない。v0.1.46 以前の Hitomado から引き継ぐデータ・資格情報の引っ越し（`%APPDATA%\Hitomado\` → `%APPDATA%\Nefos Inbox\`）はアプリ側の処理で、変わらない

### 5.2 ライセンスの有効化と定期確認（ousiass-license。NF-S18）

ライセンスは ousiass-license で行う（F-20）。実装は `internal/licensing`（SDK の包み・`Client` インターフェース）と `internal/app/licensecore`（有効化・状態・24 時間ごとの確認・Wails にバインドする `LicenseService`。API 仕様 §7.5）。

- **接続先と鍵**: `NEFOS_LICENSE_ENV` で切り替える（§5.1）。リース用の公開鍵は、staging が `internal/licensing/env.go` の `stagingLeaseKeys`、本番が license-go の `keys.go`（今は空）。更新用の公開鍵は `internal/licensing/updatekeys.go` の `stagingUpdateKeys`・`productionUpdateKeys`（今は両方空）。本番のリース用の鍵が無いあいだ、本番ビルドは基盤を使えず（`Info.Usable` が偽）、ライセンスは「このビルドではライセンスを確認できません」になる（起動は止めない。仮決め。NF-D07）。基盤を使えないとき・Android では、状態は常に `unavailable` で、操作は何も通信せず断る（`licensing.NewDisabled`）
- **有効化と確認**: `Activate(キー)` でこの端末を登録して署名つきのリースを得る（初回はオンライン必須）。`Check` は起動時と 24 時間ごと（仮決め D-13。実行はアプリ側の `licensecore`）に保存済みのリースをサーバーで確かめる。通信できない・5xx・429 はエラーにせず保存済みのリースで判定する（オフラインの猶予は 7 日。D-04）。**403・404 の明確な拒否だけが「停止」になる**。台数の上限は `DeviceLimitError`（端末の一覧つき）で、`DeactivateDevice` で別の端末を解除して `Activate` をやり直す。`Deactivate` はこの端末の登録を解除して保存したキー・リースを消す
- **保存**: キーとリースは SDK が `os.UserConfigDir()/ousiass/nefos-inbox/license.json`（0600。一時ファイルへ書いて rename）に保存する（仮決め D-10）。SQLite・資格情報ストアには置かない（§6）。画面にはマスクしたキー（`MaskedKey`）しか出さない（NF-S18）
- **状態の伝え方**: 状態（有効・支払いの未確認・停止の理由・オフライン・時計のずれ・リースの確認不可）を `license:status` で発行し、設定の「ライセンス」タブと上部の帯がバインディングを呼び直して描く。**利用の制限（鍵なし・停止中に機能を止める）はしない**（別の Issue で決める）。更新 API のエラーでライセンスを失効させない（§5.1）

### 発行イベント

| イベント名 | ペイロード | 契機 |
|-----------|------------|------|
| `sync:updated` | `{ accountId, changedThreadIds[] }` | 差分同期でキャッシュが更新された |
| `account:status` | `{ accountId, status, message? }` | `active`／`syncing`／`needs_reauth`／`error` が変化した |
| `notify:open-thread` | `{ accountId, threadId }` | 通知クリック |
| `update:available` | `{ version, currentVersion, notes?, size? }` | 新しい版を検出（正式版だけ。更新の確認〔§5.1〕で見つかったとき。「あとで」にした版は次の起動まで出さない） |
| `update:status` | `{ stage, version?, message? }` | 更新の進みの変化（`stage`: `none`／`downloading`／`ready`〔入れ替え待ち〕／`failed`。`message` は失敗・注意の文面） |
| `license:status` | `LicenseStatus`（API 仕様 §7.5） | ライセンスの状態の変化（有効化・解除・定期確認の結果）。ペイロードにキーそのものは載せない |
| `app:before-quit` | なし | トレイの「終了」（フロントが下書きを保存して `AckBeforeQuit`） |
| `files-dropped` | `{ files }` | ファイルドロップ（添付） |

## 6. データの置き場所

| データ | 保存先 | 備考 |
|--------|--------|------|
| リフレッシュトークン・Client Secret・AI API キー・ChatGPT ログインのトークン | Windows 資格情報マネージャー（Android は EncryptedSharedPreferences。鍵は Android Keystore） | `nefos-inbox/<種別>/<ID>` 形式のキー名（v0.1.46 までの `hitomado/<種別>/<ID>`〔Windows のサービス名は `Hitomado`〕は、読んだときに新しい名前へ移す。`secrets.WithLegacy`）。Android で Keystore の鍵が失われたときは、保存済みの値が空になり、`secrets.ErrKeyLost`（`ErrNotFound` も満たす）で「要再接続」へ案内する |
| アカウント・OAuth クライアント（Secret を除く）・署名・設定・同期状態・スレッド／メッセージのメタデータ・スニペット・連絡先候補 | SQLite（`%APPDATA%\Nefos Inbox\hitomado.db`、WAL） | 本文・添付は保存しない（NF-S08） |
| メッセージ本文・添付データ | Go プロセスのメモリ（LRU・直近 50 スレッド） | NF-S09 |
| 下書き | **Gmail の下書き**（`users.drafts`） | ローカルに保存しない。例外: 送信元未選択の新規作成はメモリのみ |
| ログ | `%APPDATA%\Nefos Inbox\logs\`（JSON Lines。5 MB×5 世代・30 日） | NF-S10 |
| MCP トークン | Windows 資格情報マネージャー（`nefos-inbox/mcp_token`。Android は上と同じ暗号化ストア） | NF-S13 |
| ライセンスのキー・リース（Android では持たない） | `os.UserConfigDir()/ousiass/nefos-inbox/license.json`（0600。SDK が保存。SQLite・資格情報ストアには置かない） | NF-S18。§5.2 |
| 更新ファイル・入れ替え前の記録 | `<データ領域>/updates/`（0700）。ダウンロードした更新ファイルと `pending.json`（0600。入れ替える前の版と入れる版） | NF-S17。§5.1 |
| ローカルAI（Ollama）の本体・モデル（managed。#458） | `%LOCALAPPDATA%\Nefos Inbox\localai\ollama\`（`os.UserCacheDir()` 配下。`downloads\`〔導入中の zip。展開後に消す〕・`runtime\`〔`ollama.exe` と `VERSION`〕・`models\`〔`OLLAMA_MODELS`〕） | 数 GB になるため、ローミングの `%APPDATA%` ではなく Local に置く。「ローカルAIを削除」で丸ごと消える |
| Ollama の鍵ファイル（Ollama 自身が作る。#458） | `%USERPROFILE%\.ollama\id_ed25519` | Ollama が初回の起動で作る（Nefos Inbox は読み書きしない）。「ローカルAIを削除」でも消さない |

## 7. 通信フロー

### 7.1 アカウント追加（BYO OAuth）

```mermaid
sequenceDiagram
  participant U as 利用者
  participant FE as フロント
  participant AS as AccountService
  participant OA as oauth
  participant BR as システムブラウザ
  participant GO as Google
  participant KS as 資格情報ストア
  participant DB as SQLite

  U->>FE: アカウント追加（OAuth クライアント選択）
  FE->>AS: StartAddAccount(oauthClientId)
  AS->>OA: ループバック待受を開始（127.0.0.1:ランダム）＋PKCE/state 生成
  OA->>BR: 認可 URL を開く
  BR->>GO: 同意
  GO-->>OA: リダイレクト（code, state）
  OA->>GO: トークン交換（code_verifier）
  GO-->>OA: access / refresh token
  OA->>GO: userinfo（email, name）
  AS->>KS: refresh token を保存
  AS->>DB: accounts を作成（表示名・色）
  AS-->>FE: Account
  AS->>AS: 初回同期を開始
```

Android も同じ流れ（ループバック＋PKCE）で、ブラウザは `Android.OpenURL`（Intent）で開く。ブラウザに出ている間にプロセスが止められると待受が消えて認可は完了できないため、`oauth.Tracker` が認可の開始から終了までの印（時刻のみ）を資格情報ストアに残し、残っていれば次の起動で `AccountService.TakeInterruptedAuth` が一度だけ検出して、画面が「やり直し」を案内する（[Android ビルド §14](../environment/android.md#14-google-oauth-のリダイレクト方式86)）。Windows は `Tracker` を持たない。

### 7.2 差分同期と新着通知

```mermaid
sequenceDiagram
  participant SC as sync.Scheduler（アカウントごと）
  participant GM as gmail.Client
  participant DB as store
  participant NT as notify
  participant FE as フロント

  loop 60秒ごと（手動更新でも起動）
    SC->>GM: history.list(startHistoryId)
    alt 成功
      GM-->>SC: 変更（追加・ラベル変更・削除）
      SC->>GM: 変更スレッドの threads.get(format=metadata)
      SC->>DB: スレッド・メッセージを upsert、history_id 更新
      SC->>NT: 未読の INBOX 新着があれば通知（初回・リセット同期は除く。設定「通知するメール」が「メインだけ」〔既定〕ならカテゴリのラベルが付く新着は除く。#395）
      SC->>FE: sync:updated
    else historyId 失効(404)
      SC->>GM: INBOX 最新 200 スレッドを再取得
      SC->>DB: 置換（通知なし）
    else invalid_grant
      SC->>DB: status = needs_reauth
      SC->>FE: account:status
    else invalid_client／unauthorized_client（OAuth クライアントの資格情報の拒否）
      SC->>DB: status = needs_reauth（理由: OAuth クライアントの設定を確認）
      SC->>FE: account:status（message つき。自動再試行は止める）
    end
  end
```

#### Android のバックグラウンド同期（#88）

Android は前面にいないアプリを止めるため、アプリを閉じている間は WorkManager の定期実行（15 分間隔・ネットワーク接続が条件）が `SyncWorker` を起こし、Go の `internal/headless`（Wails に依存せず、store・gmail・sync だけを組む）で「1 回だけ同期して新着を返す」。通知は Java の `NotificationManager`（アカウント別チャネル・グループ化）が出し、タップで `MainActivity` を開いて `notify:open-thread` でスレッドを開く。アプリ本体と同じプロセスで Worker が動くときは、Go の `Gate` が二重の同期を避ける。Pub/Sub・FCM・前面サービスは使わない。詳細は [Android ビルド §15](../environment/android.md#15-バックグラウンド同期と新着通知88)。

```mermaid
sequenceDiagram
  participant WM as WorkManager（15 分）
  participant SW as SyncWorker（Java）
  participant HL as headless.SyncOnce（Go）
  participant GM as gmail.Client
  participant DB as store
  participant NM as NotificationManager

  WM->>SW: 起動（プロセスが無ければ OS が起こす）
  SW->>HL: JNI（libwails.so。資格情報は SecureStore を呼び戻して読む）
  alt アプリ本体が同じプロセスで動いている
    HL->>HL: アプリ本体のスケジューラに「今すぐ 1 回更新」を頼む（通知はアプリ本体の経路）
  else
    HL->>GM: アカウントごとに差分同期（60 秒ループと同じ cycle）
    GM->>DB: 反映（新着の判定は DB の ApplyThread）
    HL-->>SW: 新着・アカウントごとの結果（JSON）
    SW->>NM: スレッドごとの通知＋アカウントのサマリー、要再接続は 1 回だけ
  end
```

### 7.3 返信送信（送信元強制・確認トークン）

```mermaid
sequenceDiagram
  participant U as 利用者
  participant FE as フロント
  participant CS as ComposeService
  participant DM as domain（SenderPolicy・reply）
  participant GM as gmail.Client
  participant DB as store

  U->>FE: 返信を書いて送信
  FE->>CS: PrepareSend(sessionId, content, {archiveAfterSend})
  CS->>DB: スレッドの所有アカウントを取得
  CS->>DM: 送信元ポリシー検証（session.accountId == スレッドのアカウント）
  alt 不一致
    DM-->>CS: ErrSenderMismatch
    CS-->>FE: SENDER_MISMATCH（確認ダイアログも出さない）
  else 一致
    CS-->>FE: SendPreview（確認トークン・警告）
    FE->>U: 送信確認ダイアログ（送信元・宛先・本文を表示）。設定「送信前に確認画面を出す」がオフで警告も無いときだけ省く
    U->>FE: 「<送信元> から送信」を確定
    FE->>CS: Send(sessionId, confirmToken, content)
    CS->>CS: トークン・内容ハッシュを検証
    CS->>DM: 宛先・件名・ヘッダ・引用・署名を確定
    CS->>GM: messages.send(raw MIME, threadId)
    GM-->>CS: messageId
    opt 送信してアーカイブ
      CS->>GM: threads.modify(INBOX 除去)
    end
    CS->>GM: drafts.delete（下書きがあれば）
    CS->>DB: 連絡先候補を加算、スレッドを更新
    CS-->>FE: SendResult
  end
```

設定「送信前に確認画面を出す」（F-06。#313）がオフのときは、確認ダイアログを省くのはフロントの送信フローだけで、`PrepareSend` を呼んでそのトークンですぐ `Send` を呼ぶ（バックエンドの検証・送信元の強制・確認トークンは省かない）。`SendPreview.warnings` が 1 件でもあるときは、設定がオフでもダイアログを出す。`Ctrl+Enter` も同じ経路を通る。

契約の詳細（トークン仕様・エラーコード）は [バインディング仕様 §5.2](../api/endpoints.md#52-送信前確認と送信確認トークン) を参照。

`messages.send` がリクエストを送った後に応答を受け取れず失敗した場合は、`gmail.Client` が Gmail の送信済みを確認し（独自ヘッダ `X-Hitomado-Send-Id` と `in:sent` 検索）、見つかれば成功として扱う。見つからない・確認できないときは `SEND_UNCERTAIN` を返し、再送を促さずアーカイブ・下書き削除もしない（二重送信を避けるため）。接続前の失敗と送信前の期限切れは `OFFLINE`（再送可）、送信前のキャンセルは `CANCELLED`。詳細は同 §5.2 を参照。

### 7.4 AI 下書き

```mermaid
sequenceDiagram
  participant FE as フロント
  participant AI as AIService
  participant CS as ComposeService
  participant GM as gmail.Client
  participant PV as ai.Provider
  FE->>AI: GenerateReplyDraft(sessionId, requestId, instruction?)
  AI->>CS: 作成セッションから送信元アカウントとスレッドを取得（返信・全員に返信のみ。new／forward は VALIDATION）
  AI->>AI: 機能の選択（app_settings の ai.features.draft）を読み、選んだ AI の同意済み・キー設定済み（ChatGPT プランはログイン済み。期限が近ければトークンを更新）を確認。未選択・つながっていないときは別の AI へ切り替えず AI_NOT_CONFIGURED（#376）
  AI->>GM: threads.get(format=full)（メモリ LRU を優先）
  AI->>PV: 生成要求（直近 5 メッセージ・20,000 文字以内＋あれば利用者の指示。指示は別枠で 2,000 文字まで）
  Note over AI,PV: 設定にエフォートがあれば要求に載せる（Anthropic: output_config.effort／OpenAI 互換: reasoning_effort／ChatGPT: reasoning.effort）。無ければ載せない
  PV-->>AI: 本文テキスト
  AI-->>FE: 下書き本文（フロントがエディタに挿入。送信は行わない）
```

**機能ごとの AI の選択（#376）**: どの AI・モデルを使うかは機能ごとに `app_settings` の `ai.features`（`draft`＝返信・新規作成、`threadAi`＝スレッドの要約・質問、`inboxZero`）に持ち、OpenAI 互換の Base URL はつなぎ先として `ai.connection` に持つ（API キー・トークンは資格情報ストア）。要約・質問は `draft` の選択に頼らず、`threadAi` が未選択なら別の機能の AI へ切り替えず `AI_NOT_CONFIGURED` で止める。実行の入口は `aicore.FeatureAI(ctx, feature)`（選んだ AI を `SelectedAI` で返す）と、その機能の前提確認 `precheck`（選択・資格情報・モデル・Base URL・同意の順に確かめ、欠けていれば `AI_NOT_CONFIGURED`／`AI_CONSENT_REQUIRED`）。以前の `ai.config` は、起動時のマイグレーション `00002_ai_features`（`internal/store/migrations`）で `ai.features.draft` と `ai.connection` に移し、続く `00003_ai_thread_feature` が `ai.features.threadAi` に `draft` と同じ値を写し、読み取りの互換経路は持たない。

ChatGPT プランでは、ログイン（`SignInChatGPT`）で得たトークンを `internal/siwc` が資格情報ストアに保持し、`PV` は Responses API（`store: false`・`stream: true`）を呼ぶ。生成中に 401 を受けたときは 1 度だけトークンを更新してやり直し、更新できなければ再ログインを案内する。複数の ChatGPT アカウントはアカウントごと（`client_id` ごと）にトークンと登録を分けて保存し、使用中のアカウントのトークンで生成する。ログイン・更新・ログアウトの手順は [バインディング仕様 §6.2](../api/endpoints.md#62-chatgpt-プランsign-in-with-chatgpt)。

**新規作成（#365）**: フロントは `GenerateNewDraft(sessionId, requestId, instruction, { subject, to })` を呼ぶ。スレッドが無いので `threads.get` は呼ばず、`CS` から `new` セッションの送信元アカウントだけを取り（`new` 以外は `VALIDATION`）、指示（必須。空は通信前に `VALIDATION`）・入力済みの件名と宛先（To のみ）・送信元の表示名と署名から、新規作成用のプロンプトで `PV` を呼ぶ。同意・キー・エフォート・中止・エラーは返信と同じ経路（`aicore.generateDraft`）。

生成中の中止はフロントが `CancelGenerate(requestId)` を呼び、`GenerateReplyDraft`／`GenerateNewDraft` は `CANCELLED` で reject される。契約は [バインディング仕様 §6](../api/endpoints.md#6-aiservice)。

### 7.4b 下書きの一覧（#366）

```mermaid
sequenceDiagram
  participant FE as フロント
  participant CS as ComposeService
  participant GM as gmail.Client
  FE->>CS: ListDrafts(accountIds)
  par アカウントごとに並列
    CS->>GM: ListDrafts(accountId, 100)
    GM->>GM: drafts.list（ID を先頭から 101 件まで）
    GM->>GM: drafts.get(format=metadata) を 4 並列（宛先・件名・snippet・In-Reply-To）
  end
  CS-->>FE: DraftList（更新の新しい順。失敗したアカウントは failures）
  FE->>CS: OpenCompose(mode, accountId／ref, draftId)（行を開く）
  FE->>CS: DiscardDraft(ref)（破棄。確認のモーダルのあと）
  CS->>GM: drafts.delete（404 は成功）
```

一覧は Gmail の下書きそのもので、アプリには保存しない。`gmail.Client.ListDrafts` が ID の収集と各下書きの読み込みをまとめ（一覧のあとで消えた下書きは除く）、`ComposeService` がアカウントをまたいで更新日時の新しい順に並べる。呼び出しはアカウントごとのレート制限（units）を通る。契約は [バインディング仕様 §5](../api/endpoints.md#5-composeservice)。

### 7.5 スレッドの AI 要約

```mermaid
sequenceDiagram
  participant FE as フロント
  participant AI as AIService
  participant GM as gmail.Client
  participant PV as ai.Provider
  FE->>AI: SummarizeThread(ref, requestId)
  AI->>AI: 機能の選択（ai.features.threadAi。「AI で下書き」の選択は見ない）を読み、選んだ AI の同意済み・キー設定済み（ChatGPT プランはログイン済み。期限が近ければトークンを更新）を確認（別の AI へは切り替えない）
  AI->>GM: threads.get(format=full)（メモリ LRU を優先）
  AI->>AI: 下書きを除き、全メッセージを古い順にテキスト化（合計 40,000 文字を目安。超えたら古いものから外す）
  AI->>PV: 要約の要求（本文は信頼しない入力の枠。エフォートは設定にあれば載せる）
  PV-->>AI: 要約テキスト
  AI-->>FE: ThreadAIResult（text・includedCount・totalCount）
  Note over FE: フロントがメモリにだけ保持して AI パネルに表示する。Go・DB・ログには残さない
```

スレッドは `ref` だけで指定する（作成セッションを使わない）ので、返信を開いていなくても呼べる。使う AI は「機能ごとに使う AI」の「要約・質問」（`threadAi`）で選んだもので、「AI で下書き」（`draft`）の選択とは別（未選択なら `AI_NOT_CONFIGURED`。`draft` へは切り替えない）。同意・トークンの更新・3xx を追従しない扱い・中止（`CancelGenerate`）は §7.4 と同じ。契約は [バインディング仕様 §6](../api/endpoints.md#6-aiservice)。

### 7.6 スレッドへの AI 質問

```mermaid
sequenceDiagram
  participant FE as フロント
  participant AI as AIService
  participant GM as gmail.Client
  participant PV as ai.Provider
  FE->>AI: AskAboutThread(ref, requestId, question, history)
  AI->>AI: question・history を検証（空・2,000 文字超・会話の形・20 件／20,000 文字超は VALIDATION。通信しない）
  AI->>AI: 機能の選択（ai.features.threadAi）を読み、選んだ AI の同意済み・キー設定済み（ChatGPT プランはログイン済み。期限が近ければトークンを更新）を確認（別の AI へは切り替えない）
  AI->>GM: threads.get(format=full)（メモリ LRU を優先）
  AI->>AI: 下書きを除き、全メッセージを古い順にテキスト化（§7.5 と同じ。合計 40,000 文字を目安）
  AI->>PV: 役割の指示（system）＋スレッド（信頼しない先頭の user）＋history（user／assistant）＋question（最後の user）
  PV-->>AI: 回答テキスト
  AI-->>FE: ThreadAIResult（text・includedCount・totalCount）
  Note over FE: 質問と回答をメモリの会話に加える。Go は会話を持たない（毎回 history を受け取る）
```

会話はフロントの `threadAiStore` だけが持ち、Go はリクエストの間しか持たない（ステートレス）。会話の長さ（最新 10 往復・20,000 文字）に収めるのはフロントで、Go は超えたものを黙って切り詰めず `VALIDATION` にする。入力の組み立て・同意・中止は §7.5 と共通。契約は [バインディング仕様 §6](../api/endpoints.md#6-aiservice)。

### 7.7 Inbox Zero（不要なメールの候補の判定）

```mermaid
sequenceDiagram
  participant FE as フロント
  participant AI as AIService
  participant GM as gmail.Client
  participant CL as ai.Classifier（選んだ AI）
  participant IS as InboxService
  FE->>AI: FindInboxZeroCandidates(refs, requestId)
  AI->>AI: 検証（requestId・refs は重複を除き 100 件まで・理由が 1 つ以上オン。通信しない）
  AI->>AI: AI の理由（広告・カレンダー・通知・ニュースレター）が 1 つでもオンなら、Inbox Zero に選んだ AI（`ai.features.inboxZero`。未選択で Jev のキーがあれば Jev）のキー・ログイン（AI_NOT_CONFIGURED）と同意（AI_CONSENT_REQUIRED）を確認して Classifier を作る
  loop refs を最大 4 件（ローカルAIは 1 件）ずつ並行に
    AI->>GM: threads.get(format=full)（メモリ LRU を優先）
    Note over AI: 判定はスレッドの最後の 1 通（下書きを除く）を見る
    alt 返信済みがオンで、最後の 1 通が自分の送信（SENT ラベル、または差出人が受信アカウントのアドレス）
      AI->>AI: 端末内で判定。候補（理由 = 返信済み）。AI には送らない
    else 広告・カレンダー・通知・未読のニュースレターのどれかがオン
      AI->>CL: Classify(最新の下書きでないメッセージの差出人・件名・メールの形の手がかり（パートの種類・添付の種類と拡張子）・本文の先頭約 500 文字)
      CL-->>AI: 選ばれた選択肢と、その確率（Jev）または確信度（チャット系のモデル）
      AI->>AI: オンの理由で 0.8 以上のときだけ候補（other・オフの理由・既読のニュースレターは候補にしない。カレンダーも AI が「カレンダー」を選んだときだけ）
    end
  end
  AI-->>FE: InboxZeroResult（candidates・examined・skipped）。アーカイブはしない
  FE->>FE: 確認の一覧（最初は全部チェック済み）を出す
  FE->>IS: Archive(チェックしたものだけ。Yes のときのみ)。「元に戻す」は Unarchive
```

理由の優先順位は **返信済み → AI** で、1 スレッドの理由は 1 つ。カレンダーの招待・通知は端末内では判定せず、AI の選択肢の 1 つ（`calendar`）として判定する（通知の選択肢の説明からカレンダーを除き、重ならないようにする）。カレンダーがオフのとき、AI が「カレンダー」を選んだメールは候補にしない（別の理由に寄せない）。端末内で判定するのは返信済みだけで、返信済みだけがオンなら AI の前提（選択・キー・同意）は検査しない。カレンダーだけをオンにした場合は AI の前提が要る。

**Classifier**（`ai.Classifier`）は 2 実装ある。**Jev**（`internal/ai/jev.go`。`POST /v1/systemone` の choice 質問。全選択肢の確率を返す）と、**チャット系**（`internal/ai/chatclassifier.go`。Anthropic・OpenAI 互換・ChatGPT プランの `Provider` が持つチャットの呼び出しに、system 指示で選択肢を渡し、`{"choice","confidence"}` の JSON を返させる）。後者は確率を返せないため、確信度を「選んだ選択肢の確率」として同じ下限 0.8 に当てる。形式が崩れた応答・選択肢にない答えは `ErrFailed`（そのスレッドだけ `skipped`）。メールの内容は user メッセージの `<email>` の中だけに入れ（本文中の `<email`・`</email` は `<` を `&lt;` に置き換え、区切りが崩れないようにする。#384）、system 指示には入れない。どちらも `Deps.Classifier`（`deps.ClassifierFactory`。`run.go` では `ai.NewClassifierFor`）で、選んだプロバイダ・モデル・送信先から作る。

判定とアーカイブは分かれていて、Go の `FindInboxZeroCandidates` は候補を返すだけである。アーカイブは利用者が一覧で確認して Yes を押したときに、通常のアーカイブ（F-04）と同じ `InboxService.Archive`／`Unarchive` で行う。選んだ AI の 401／403・429・ChatGPT プランの利用枠の上限・対象外は全体を止め、それ以外の 1 スレッドの失敗は `skipped` に数えて続ける。中止（`CancelGenerate`）は `CANCELLED` で結果を捨てる。送信先は選んだ AI のもの（Jev は `api.typesafe.ai` で固定）で、同意はそのプロバイダ＋送信先ごとに保存する（[非機能要件 §2](../requirements/non-functional.md#2-プライバシー外部通信)）。契約は [バインディング仕様 §6.3](../api/endpoints.md#63-inbox-zerofindinboxzerocandidates314)。

### 7.8 ローカルAI（導入から生成まで。#458）

Windows でだけ使える。アプリが用意する Ollama（managed）を、導入 → モデルの取得 → 生成の順に使う。ここで動くのは `internal/localai` の `Manager` で、生成そのもの（OpenAI 互換の Chat Completions）は `ai` の `local` プロバイダが行う。契約は [バインディング仕様 §6.4](../api/endpoints.md#64-localaiserviceローカルaiollamaの管理windows-のみ458)。

```mermaid
sequenceDiagram
  participant FE as フロント
  participant LS as LocalAIService
  participant MG as localai.Manager
  participant GH as github.com
  participant OL as ollama.exe serve（127.0.0.1:ポート）
  participant AI as AIService
  FE->>LS: InstallLocalAI()（「Ollama を導入」。ボタン押下のみ）
  LS->>MG: StartInstall（ジョブは 1 つ）
  MG->>MG: 空き容量の確認（ダウンロード＋展開後＋1 GiB）
  MG->>GH: 固定版 v0.40.17 の zip（HTTPS・github.com／*.githubusercontent.com のみ）
  MG->>MG: サイズ・SHA-256 の照合 → runtime.tmp-* へ展開（zip-slip 拒否）→ runtime\ へ rename
  MG-->>FE: localai:status（段階・進捗。250ms に 1 回まで。「中止」は CancelLocalAIJob）
  FE->>LS: PullLocalAIModel(name)（「取得」。カタログの 3 モデルだけ）
  LS->>MG: StartPull（空き容量の確認: モデルの大きさ＋1 GiB）
  MG->>OL: Acquire（未起動なら起動。OLLAMA_HOST=127.0.0.1:空きポート・OLLAMA_NO_CLOUD=1 ほか。/api/version が 200 になるまで最長 60 秒）
  MG->>OL: POST /api/pull（NDJSON。digest ごとの completed を合計して進捗にする）
  OL->>OL: registry.ollama.ai からモデルを取得（Ollama のプロセスが通信する）
  MG-->>FE: localai:status（進捗・完了。中止は接続を閉じる。取り直すと続きから）
  FE->>AI: GenerateReplyDraft など（provider = local）
  AI->>MG: Acquire（必要なら起動。接続先の Base URL を受け取る）
  AI->>OL: POST /v1/chat/completions（Authorization なし・300 秒）
  OL-->>AI: choices[0].message.content
  AI->>MG: release（使い終わり）
  Note over MG,OL: 最後の release から 10 分、StopLocalAI、アプリ終了で止める（Job Object により異常終了でも子ごと止まる）
```

- **managed の流れ**: `Acquire` は未起動のときだけ `ollama.exe serve` を起動し、使用中の数を数える。生成が終わると release し、最後の利用から 10 分でアイドル停止する。モデルのメモリは `OLLAMA_KEEP_ALIVE=5m` で先に降りる。常駐はしない。取得済みの判定は Ollama を起動せず、`models\manifests\registry.ollama.ai\library\<名前>\<タグ>` のファイルの有無で行う（画面の状態表示で Ollama を起こさない）
- **external の流れ**: Base URL（利用者が指定した、すでに動いているサーバー）へ直接生成し、`Manager` は使わない。API キーは任意で、ある場合だけ `Authorization` を付ける
- **同意**: 送信先が loopback（managed、または external の `localhost`／`127.0.0.1`／`::1`）なら、メールの内容が PC の外へ出ないので同意を取らない。loopback 以外の external だけ、`openai` と同じく「プロバイダ＋送信先」の同意を取る（`AI_CONSENT_REQUIRED`）。同意の保存は F-08 の `app_settings.ai.consent` を使う
- **使えない PC**: `localai.Options.Support`（既定は OS の検査。結果は `Status.Supported`・`UnsupportedReason`）が Windows 以外・ARM64 の Windows（x64 エミュレーションでも。`IsWow64Process2`）・Windows 10 22H2（build 19045）より古い・物理メモリ 7 GiB 未満（8 GB の PC は予約領域のため利用可能な物理メモリが 8 GiB を下回って報告されるので、8 GiB ちょうどではなく 7 GiB で判定する）を判定し、その理由（日本語 1 文）を `LocalAIStatus.unsupportedReason` として返す
- **ジョブの失敗**: 通信・サイズ不一致・SHA-256 の不一致・展開の拒否・起動の失敗などは、途中のファイルを消して `LocalAIStatus.lastError` に日本語 1 文で残す（次のジョブで消える）。Ollama の標準出力・標準エラーは捨てる（メモリにもファイルにも持たない。メール本文・プロンプト・応答はログに出さない。NF-S10）。ダウンロードは応答ヘッダーを 30 秒待ち、60 秒バイトが届かなければ止めて「ダウンロードが進まなくなったため止めました。」を残す（`Options.StallTimeout`）。導入・取得のジョブ中の `Stop` は `ErrBusy`。`Close` は待ちの合計を 3 秒に抑え、起動中の準備は `baseCtx` で中止して起動直前にも終了済みかを確かめる（アプリ終了ではローカルAIの停止を同期の停止と並行に走らせ、終了の猶予 5 秒を食わない）。画面向けの失敗の理由は `localai.UserMessage` で取り出し、削除・起動の失敗に自分の文面を出す。ローカルAIの生成の通信エラー（`net.Error`）は `OFFLINE` ではなく `AI_FAILED`（「サーバーに接続できませんでした」。再試行可）、managed でカタログのモデルが未取得なら前提の検査で `AI_NOT_CONFIGURED`、Inbox Zero のローカルAIは同時 1 件
- Windows での動作（Job Object・`CREATE_NO_WINDOW`・`IsWow64Process2`・Ollama の起動と取得）は、Linux 上の Ollama v0.40.17 の動作確認（`/api/version`・Host ヘッダ検査・`OLLAMA_NO_CLOUD`・`/api/pull` の NDJSON・`/v1/chat/completions`）に基づくもので、**実機の Windows では未確認**

## 8. 主要な設計判断

| 判断 | 採用 | 理由・トレードオフ |
|------|------|--------------------|
| 本文キャッシュ | しない（メモリ LRU のみ） | ディスクに本文を残さずプライバシーを優先。開くたびに通信し、オフラインでは本文を読めない |
| 受信箱の「続きを読む」 | アカウントごとに `threads.list` の `pageToken` を保持して追加取得 | ローカルキャッシュ外の古いスレッドも辿れる。`nextPageToken` の永続化が必要（ER 参照） |
| 検索 | 結果を DB に保存せず DTO のみで返す（カーソルはアカウントごとの `pageToken` を埋め込んだ不透明文字列で、サーバー側に状態を持たない） | ローカル全文検索を持たない方針（F-09）。結果への操作は Gmail に反映し、ローカルに行があれば更新する。迷惑メールの一覧（F-04c）も同じ経路（`SearchQuery.inSpam` で `labelIds=SPAM`・`includeSpamTrash=true`）で引く。一覧の結果は保存せず、一覧・初回同期の取得は `INBOX` のみ。ただし開いて既読にした・操作した・差分同期（history）で変更が見つかった迷惑メールのスレッドは `in_inbox=0` の行として残り（受信箱・未読数・通知には入らない）、`left_inbox_at` から 90 日の保持期間で削除する |
| 下書き | Gmail 下書きのみ（ローカル保存なし） | 二重管理を避ける。編集中の異常終了は直近の自動保存分までとなる |
| 送信前確認 | `PrepareSend` が確認トークンを発行し、`Send` がトークンと内容ハッシュを検証する（Go 側でも強制） | 確認ダイアログを経ない送信、確認後に宛先・本文を変えた送信をバックエンドで拒否できる。API は 2 段階になる。**送信元の整合性（`SENDER_MISMATCH`）も同時に検証**し、`From` は `accounts.email` のみから生成する |
| 添付の受け渡し | ファイルパスをバインディングで渡し、Go が読む | 大きなデータをブリッジで往復しない。ドラッグ＆ドロップは Wails のファイルドロップイベントからパスを得る |
| インライン画像（`cid:`） | Go が取得して `data:` URL に埋め込んで表示用 HTML を返す。画像 1 枚 5 MiB 超は取得せず、1 メッセージの `data:` URL 合計 10 MiB（`appcore.MaxInlineDataBytes`）を超える参照は `cid:` のまま残し、表示されない（通知なし。[F-03](../requirements/functional.md)） | 既定の表示は `img-src data:` のみで足りる。リモート画像は既定でブロックし、「画像を表示」を押したメッセージだけ WebView が HTTPS で直接取得する（**外部通信の例外**。`srcdoc` の iframe は親の CSP を継承するため、ホストの CSP に `img-src https:` が必要。取得先はメール本文が指定したホストで、本アプリ側のサーバーへの通信ではない） |
| OAuth クライアント | 複数登録・アカウントごとに選択 | Workspace の「内部」アプリは他社アカウントで使えないため（F-01） |
| 作成セッション | `ComposeService` が返信・転送・新規のセッション（送信元・スレッド・元メッセージ・添付・下書き ID）をメモリに保持する。フロントは本文などの入力内容のみ都度渡す | 送信元の整合・転送の元添付引き継ぎ・`In-Reply-To`／`References` を Go 側で完結できる。セッションの管理と破棄（最終操作から 24 時間）が必要。契約は [バインディング仕様 §5・§9](../api/endpoints.md#5-composeservice) |
| ローカルAI | Ollama だけを管理する（llama.cpp などの他のランタイムは扱わない）。生成は OpenAI 互換の Chat Completions（`POST {base}/chat/completions`）で、既存の `openai` 互換の経路と同じ形にする。置き場所は `%LOCALAPPDATA%`（`os.UserCacheDir()`）。送信先が loopback のときは同意を取らない（#458） | 導入・起動・取得の実装を 1 つ（Ollama）に絞り、検証と保守の範囲を小さくする。Ollama は OpenAI 互換の API を持ち、external（LM Studio など）とも同じ生成経路を共有できる。数 GB のモデルをローミング同期されうる `%APPDATA%` に置くと、他の PC へ複製されたりプロファイルが肥大化したりするため Local に置く。loopback の送信先ではメールの内容が PC の外へ出ないので、同意は意味を持たない（loopback 以外の external は同意を取る）。トレードオフ: ランタイムの選択肢が無く、Ollama の更新は固定版（v0.40.17）の更新に合わせて埋め込みのサイズ・SHA-256 を更新する必要がある。Ollama の API は認証を持たない（NF-S16。127.0.0.1 のランダムなポートだけで待ち受け、Ollama 自身の Host ヘッダ検査に任せる） |

## 9. ビルド・CI

- ローカル: `wails3 dev`（開発）、`wails3 package VERSION=X.Y.Z`（NSIS インストーラー `bin/nefos-inbox-vX.Y.Z-windows-amd64-setup.exe` を作る。`task package` も同じ）。`sqlc generate` と `wails3 generate bindings` の生成物はコミットする（差分が出ていないことを CI で検査する）
- GitHub Actions: lint（ubuntu）、test（ubuntu／windows のマトリクス。Go のテスト・vet、フロントは `bun test`）、build（`windows-latest` で `wails3 package` によりインストーラーを作り、インストール・上書き・アンインストールを検証する）、installer-arm64（`windows-11-arm` で同じ x64 のインストーラーと exe を検証する）。`main` の CI が通るたびに、nightly（`vX.Y.Z-nightly.YYYYMMDD`。`X.Y.Z` は既存の正式版タグの最大の版の patch に 1 を足したもの）を GitHub Releases に prerelease として出す（Windows のインストーラー・Android の APK・macOS〔arm64。署名・公証・staple 済みの .app の zip〕・`NOTICE`・`SHA256SUMS.txt`。ousiass-license には登録しない。NF-D01・NF-D06）。**正式版**は `vX.Y.Z` タグの push か Run workflow のときだけ作り、Windows と macOS（arm64）の更新ファイルを更新用の Ed25519 鍵で署名して R2 に置き（置く前に HEAD で確かめ、あれば失敗）、全部そろってから ousiass-license の `POST /admin/v1/releases` に登録する（staging → production の順に同じ実行の中で。GitHub の Release は作らない。NF-D07）。Secret・Variable・Environment の名前は NF-D08、置き場所・使い方は [環境構築 §4](../environment/setup.md)。値が足りないときはスキップせず失敗する
- マイグレーションは `internal/store/migrations/*.sql`（goose）を `embed` し、起動時に適用する。失敗時は起動中止（NF 可用性）

## 改訂履歴

| 版 | 日付 | 変更内容 | 変更理由 |
|----|------|---------|---------|
| 1.0 | 2026-11-02 | 新規作成 | 初版 |
| 1.1 | 2026-11-02 | §2 サニタイズ欄を NF-S04 の最終形に合わせた。§7.3 を `PrepareSend`→確認トークン→`Send` に書き換え。§8 の送信前確認を Go 側強制に変更、検索カーソルの記述を修正、作成セッションを追記 | バインディング仕様の確認トークン方式・作成セッション方式との整合 |
| 1.2 | 2026-11-02 | §2 のフロントのテストを Vitest から `bun test` に変更。§9 の CI 記述を ubuntu／windows 構成に更新 | 環境構築（bun 統一・CI マトリクス）との整合 |
| 1.3 | 2026-11-02 | 発行イベントに `app:before-quit`／`files-dropped` を追加 | バインディング仕様 1.1 との整合 |
| 1.4 | 2026-11-03 | §2 の Wails を v3.1.0 に、§9 のビルド・CI を `wails3 package`（インストーラー）に更新。§4 のレイヤー表・ディレクトリ構成に `run.go`（composition root）、`internal/platform`、`events`／`clock`／`logging` を追加し、`notify` の説明を実装に合わせた | #34、#35 |
| 1.5 | 2026-11-03 | §5 のレート制限に `messages.send`／`drafts.create` が 5xx を再試行しない例外を追記（履歴に未記録だった分） | 二重送信・重複作成を避ける実装との整合（#46。記録漏れの補正 #53） |
| 1.6 | 2026-11-03 | §2 のテスト行を `frontend/bunfig.toml` の preload による検証済みの記述に、補足を「バージョンは `go.mod` で固定している」に改めた | 環境構築 §5.3 の検証結果・`go.mod`（v3.1.0）との整合（#56） |
| 1.7 | 2026-11-03 | §4 のディレクトリ構成の `domain/` の説明を実際のパッケージ名に直した（`replyto` → `reply`、`confirm`・`contacts`・`palette`・`textconv`・`model` を追加） | 実装（`internal/domain/*`）との整合（#59） |
| 1.8 | 2026-11-03 | §7.3 に、応答を受け取れなかった送信の扱い（送信済みの確認→成功扱い／`SEND_UNCERTAIN`）への参照を追記 | バインディング仕様 §5.2 との整合（#55） |
| 1.9 | 2026-11-03 | §7.3 の `SEND_UNCERTAIN` の要約に、送信前の期限切れは `OFFLINE`・送信前のキャンセルは `CANCELLED` を追記 | バインディング仕様 §5.2 の振り分けとの整合（#66） |
| 1.10 | 2026-11-03 | §7.4 の AI 下書きのシーケンスを `GenerateReplyDraft(sessionId, requestId)` に直し、作成セッションから送信元とスレッドを引くこと・`CancelGenerate(requestId)` での中止を追記 | バインディング仕様 §6・実装（`internal/app/aicore`）との整合（#67） |
| 1.11 | 2026-11-03 | §7.2 の同期シーケンスに、`invalid_client`／`unauthorized_client` による `needs_reauth`（理由つき・自動再試行を止める）を追記 | 実装（`internal/sync/cycle.go`）・バインディング仕様 §10 との整合（#43、#69） |
| 1.12 | 2026-11-03 | 技術選定とデータ保存先に MCP・ログの形式・MCP トークンを追加 | #14 |
| 1.13 | 2026-11-03 | §8 のインライン画像に、1 枚 5 MiB・1 メッセージ合計 10 MiB の上限と超過時の動作を追記 | 実装（`internal/gmail/message.go`、`internal/app/appcore/html.go`）との整合（#6） |
| 1.14 | 2026-11-03 | §5 の AI に ChatGPT プラン（`internal/siwc`・Responses API）とモデル一覧を、§6 の保存先に ChatGPT ログインのトークンを、§7.4 に ChatGPT プランでの認証・更新を追記 | Sign in with ChatGPT（#75）、モデル一覧（#76） |
| 1.15 | 2026-11-03 | §5 に、OS ごとの機能差を `internal/capability`（`Capabilities`・`PlatformService`）で表し、Android では MCP・トレイ・多重起動の防止・ウィンドウ状態・自動更新を動かさない旨を追記 | Android 版で使わない機能の無効化（#89） |
| 1.16 | 2026-11-03 | §7.1 に、Android の認可（`Tracker` による、プロセスが止められた認可の検出）を追記 | #86 |
| 1.17 | 2026-11-03 | §7.2 に Android のバックグラウンド同期（WorkManager・`internal/headless`・Java の通知・二重同期の排他）を追記 | #88 |
| 1.18 | 2026-11-04 | §5 の ChatGPT プランに、アカウントごとにトークンと登録を分けて保存し、使用中のアカウントで生成する旨を追記 | 複数の ChatGPT アカウント（#79） |
| 1.19 | 2026-11-04 | `internal/update` に Windows 版の自動アップデート（ダウンロード・`SHA256SUMS.txt` との照合・入れ替えの指示）を追加し、§5.1 に通信先（`github.com` とリダイレクト先）・安全条件・NSIS のサイレント実行（`/S /WAIT=60 /RELAUNCH`）・インストーラーの失敗の扱いを追記。通信先の図と発行イベント（`update:status`）を更新 | #103 |
| 1.20 | 2026-11-05 | §7.4 の `GenerateReplyDraft` に任意の `instruction` を追加（プロバイダへはスレッド本文とは別枠の「利用者の指示」として渡す） | #109 |
| 1.21 | 2026-11-05 | §7.4 に、`ai.Provider` が設定されたエフォートをプロバイダごとの項目（`output_config.effort`／`reasoning_effort`／`reasoning.effort`）で要求に載せることを追記（設定が無ければ従来の要求） | #111 |
| 1.22 | 2026-11-06 | §9 の GitHub Actions に、ARM64 の Windows 11 実機（`windows-11-arm`）で x64 のインストーラーと exe を検証する `installer-arm64` を追記 | #13 |
| 1.23 | 2026-11-06 | §7.5（スレッドの AI 要約: `SummarizeThread` の通信フロー。スレッドは `ThreadRef` で指定し、全メッセージ・合計 40,000 文字を目安に渡す。保存しない）を追加 | #206 |
| 1.24 | 2026-11-06 | §7.6（スレッドへの AI 質問: `AskAboutThread` の通信フロー。Go はステートレスで、会話はフロントが `history` として毎回渡す。検証は Go、会話の長さの制限はフロント）を追加 | #207 |
| 1.25 | 2026-11-10 | Android が自動アップデートをしない理由から「署名が版ごとに変わる」を外した（APK は固定鍵で署名し、上書きインストールで更新できる） | #310 |
| 1.26 | 2026-11-13 | §1 の通信先と §2 の AI の行・§3 の構成図に、Inbox Zero の判定先 TypeSafe AI（`ai.Classifier`。`Provider` とは別）を追加 | #314 の通信先の記載漏れ（#323・#332） |
| 1.27 | 2026-11-13 | §7.3 に、設定「送信前に確認画面を出す」がオフ（警告なし）のときは確認ダイアログを省いて `PrepareSend` のトークンですぐ `Send` する分岐を追記 | #313 後の記載漏れ（#324・#334） |
| 1.28 | 2026-11-13 | リンクの修正（§5 の Android ビルド §10 のパス、§2 の資格情報の保管の表示を §11 に）と、§4 のディレクトリ構成に現存するパッケージ（`capability`・`mcpserver`・`siwc`・`headless`・`androidbg`・`callbackpage`・`exportfile`・`asciijson`・`synctest`・`e2e`）とルートの OS 別ファイルを追加、`ai/` の説明を現状（chatgpt・jev）に直した | 実装のファイル構成・リンクとの乖離（#327） |
| 1.29 | 2026-11-13 | §7.7（Inbox Zero: `FindInboxZeroCandidates` の流れ。返信済みは端末内で判定、広告・通知・ニュースレターは `ai.Classifier`〔Jev〕で判定し確率 0.8 以上だけを候補にする。アーカイブは `InboxService` 側）を追加 | 実装（`internal/app/aicore/inboxzero.go`）との整合（#333） |
| 1.30 | 2026-11-14 | §7.4 に新規作成の AI 下書き（`GenerateNewDraft`。スレッドを読まず、指示・件名・宛先・送信元の表示名と署名から生成）を追記し、§7.4b に下書きの一覧（`ListDrafts`・`DiscardDraft`）のシーケンスを追加した | #365・#366 |
| 1.31 | 2026-11-14 | §7.4 の前提確認を、機能ごとの AI の選択（`ai.features`・`ai.connection`）を読む形に改めた（選んだ AI だけを使い、別の AI へ切り替えない）。旧 `ai.config` はマイグレーションで移した | #376 |
| 1.32 | 2026-11-14 | §7.7（Inbox Zero）を書き直した。「返信済み」は最後の 1 通（下書きを除く）が自分の送信のときだけにし、カレンダーの招待・通知を端末内の判定で追加（優先順位は 返信済み → カレンダー → AI。カレンダーがオフなら AI にも聞かず除外）。判定の AI は `ai.features.inboxZero` で選んだ AI（未選択で Jev のキーがあれば Jev）にし、チャット系の Classifier（確信度の JSON）を追加した | #377 |
| 1.33 | 2026-11-15 | §7.7（Inbox Zero）のカレンダーの判定を、端末内の判定（MIME のパート・送信元）から Classifier の選択肢（`calendar`）に改めた。優先順位は 返信済み → AI。カレンダーだけがオンのときも AI の前提を検査する。MIME のパートによる判定の記述を削除した | #377 |
| 1.34 | 2026-11-15 | §7.4・§7.5・§7.6 で、要約・質問の AI の選択を `ai.features.draft` から専用の `ai.features.threadAi`（「要約・質問」）に改めた（未選択なら `draft` へ切り替えず `AI_NOT_CONFIGURED`）。マイグレーション `00003_ai_thread_feature` が `draft` の選択を `threadAi` へ写す（`00002` を適用済みの DB でも効く） | #376 |
| 1.35 | 2026-11-18 | §7.2 の同期のシーケンス図に、新着通知の対象（設定「通知するメール」。既定は「メインだけ」）を追記した | #395 |
| 1.36 | 2026-11-19 | 内部の名前を `nefos-inbox` にそろえた（保存先 `%APPDATA%\Nefos Inbox`・資格情報・exe・配布ファイル名・Go モジュール）。更新確認は新しい名前のインストーラーを探す（旧名の添付も Release に付ける） | #402 |
| 1.37 | 2026-11-24 | ローカルAI（Ollama。Windows のみ）を追加（#458）: ディレクトリ構成に `internal/localai`、§6 のデータの置き場所に `%LOCALAPPDATA%\Nefos Inbox\localai\ollama\{downloads,runtime,models}` と Ollama 自身が作る `%USERPROFILE%\.ollama` の鍵、§7.8 に導入 → 取得 → 生成の流れ（`Acquire`／アイドル停止）、§8 に設計判断（Ollama だけ・OpenAI 互換・`%LOCALAPPDATA%`・loopback は同意なし）を追記。`ai` の実装を 4 つ（`local` を追加）に更新 | #458 |
| 1.38 | 2026-12-13 | アプリの更新を GitHub Releases から ousiass-license 経由に全面的に改めた（§5.1。確認は起動時・6 時間ごと・手動、検証は大きさ・SHA-256・Ed25519 署名、入れ替えは「今すぐ更新」のときだけ。Windows と macOS〔arm64〕。結果の報告と `pending.json`。旧名 hitomado の互換と `SHA256SUMS.txt` の照合は廃止）。§5.2 にライセンスの有効化と定期確認（`internal/licensing`・`internal/app/licensecore`）、§3 の構成図・§4 のレイヤーとディレクトリ構成・§6 のデータの置き場所（`license.json`・`updates/`）・発行イベント（`license:status`）・§9 の CI（nightly と正式版）を追記・修正した | ousiass-license 連携（#558・#559） |
