# プロジェクト概要

## 目的

複数の Gmail／Google Workspace アドレスを 1 つの統合受信箱で確認し、正しい送信元から返信できるようにする。
アプリ切替と送信元の取り違えをなくし、複数社を並行運用する人の日常の摩擦を減らす。

## 背景

- 複数社の Workspace を並行運用すると、アカウント切替と送信元ミスが日常の摩擦になる
- 統合受信箱そのものは既存製品にあるが、日本の複数社運用向けの「誤送信防止」「会社の見分け」は弱い
- 公開者はサーバーを持たない。Gmail の制限付きスコープに対する CASA（Google のセキュリティ評価）を避けるため、利用者が自分で OAuth クライアントを用意する方式（BYO OAuth）を採る

## スコープ

### 含むもの

- 複数 Gmail／Workspace の接続（BYO OAuth。OAuth クライアントを複数登録し、アカウントごとに選択）
- 統合受信箱（アカウント色・ラベル表示）
- スレッド閲覧、既読／アーカイブ／ゴミ箱の基本操作（ラベル付け替えは余力があれば）
- 迷惑メールの閲覧（見る場所に「迷惑メール」を置き、全アカウントの迷惑メールをまとめて確認）、間違って迷惑メールに入ったものの受信箱への復帰（「迷惑メールではない」）、受信箱の迷惑メールの報告（「迷惑メールとして報告」。完全削除はしない）
- 返信・全員に返信・転送・送信してアーカイブ（受信アカウントから送信を強制、送信前の送信元確認）
- 新規メール作成（送信元の選択＋確認ダイアログ付き）、添付ファイル送信、宛先オートコンプリート、Gmail 下書き同期
- アカウント別署名
- AI 返信下書き（「AIで下書き」押下時のみ生成。送信は人。API キーのほか ChatGPT プランでのログインにも対応し、モデルは一覧から選べる）
- スレッドの AI 要約・AI への質問（「AI で要約」／質問の送信の操作のときのみ生成。質問ではそのスレッドの内容とそこまでの会話を文脈にする。結果・会話は開いている間だけメモリに持ち、保存しない）
- Inbox Zero（「Inbox Zero」ボタンを押したときのみ、「機能ごとに使う AI」で選んだ AI〔TypeSafe AI（Jev）・OpenAI など〕と、端末内の返信済み判定で不要なメールを選び、利用者が一覧で確認してからまとめてアーカイブ。カレンダーの招待・通知も選んだ AI が判定する。F-19）
- 検索（Gmail 検索クエリのパススルー、全アカウント横断）
- 新着のデスクトップ通知（トースト）とトレイ常駐
- ライセンスの有効化・定期確認（ousiass-license で発行されたキーを入れて有効化し、起動時と 24 時間ごとに確認する。サーバーに届かなくても保存済みのリースで使い続ける。この版は状態の表示と案内だけで、機能は止めない。F-20）
- アプリの更新（ousiass-license 経由。新しい版を起動時・6 時間ごと・手動で確かめて知らせ、利用者が「今すぐ更新」を押したときだけ、署名を検証して入れ替える。Windows と macOS〔Apple シリコン〕。F-16・NF-D03）
- Windows ビルド（コード署名なし。Microsoft の審査待ち）と macOS（Apple シリコン）ビルド（Developer ID の署名・公証・staple 済み）
- README（OAuth クライアント作成手順）
- UI は日本語のみ

### 含まないもの（当面）

- Android は GitHub の nightly（prerelease）の APK を手で入れる検証用の試験版のみ（NF-D06）。ousiass-license の対象外で、アプリ内のライセンス・更新の画面も出さない。Google Play での配布は当面しない
- Linux 向けの配布・Intel Mac（darwin/amd64）向けの配布
- ライセンスによる利用の制限（キーが無い・停止中のときに機能を止める）。この版は状態の表示と案内だけで、制限が要るなら別の Issue で決める
- 課金・アカウントシステム・ライセンスの購入と発行（購入・キーの発行・支払い・端末の管理画面は ousiass-license 〔`https://license.ousiass.com`〕の側にあり、本製品はそこで発行されたキーを入れて確認するだけ。F-20）
- Outlook／IMAP 汎用
- カレンダー、チーム共有、自動送信・エージェント
- 公開者側サーバー（認証中継・メール中継・テレメトリ収集）
- ローカル全文検索インデックス、本文・添付のオフライン閲覧（ローカルにはメタデータとスニペットのみ保存）
- エイリアス（Send-as）送信元、複数 PC 間の設定同期、スター・メールの完全削除（迷惑メールの閲覧・戻す・報告は含む。ゴミ箱・迷惑メールからの完全削除はしない）

## ステークホルダー / 想定ユーザー

| 区分 | 役割 | 備考 |
|------|------|------|
| 悠太さん | MVP 検証者・開発者 | 約 8 アカウントを日常運用 |
| 個人事業主・複業・経営者 | 第二ターゲット | 複数アカウント持ち。Google Cloud で OAuth クライアントを作れる程度の技術力を想定 |

## ライセンス・配布

- AGPL-3.0。GitHub（`ousiassllc/nefos-inbox`）で無料公開
- 配布は 2 本立て（NF-D01・NF-D06）:
  - 正式版（`vX.Y.Z`）は ousiass-license だけで配る（Windows〔windows/amd64〕・macOS〔darwin/arm64〕。GitHub には出さない）
  - `main` の CI が通るたびに GitHub Releases へ出す nightly（`vX.Y.Z-nightly.YYYYMMDD` の prerelease）は、Windows・macOS（arm64）・Android を添付する。ousiass-license には登録せず、自動アップデートの対象外
- Android（ousiass-license の対象外）と Windows のコード署名（Microsoft の審査待ち）は、今回の範囲外のフォローアップ

## システム全体像

```mermaid
flowchart LR
  UI[Web UI] <--> GO[Go バックエンド（Wails）]
  GO <--> G[Gmail / Workspace]
  GO <--> DB[(ローカル保存)]
  GO <--> AI[AI API（利用者のキー／ChatGPT プラン）]
  GO <--> TS[TypeSafe AI（Jev を選んだときの Inbox Zero の判定）]
  GO <--> OL[ousiass-license（ライセンスの確認・アプリの更新）]
```

アーキテクチャの詳細は [アーキテクチャ設計](architecture/overview.md) を参照。

## ドキュメントマップ

このプロジェクトの仕様は以下のドキュメントで構成される。実装時はそれぞれ参照すること。

| ドキュメント | パス | 概要 |
|------------|------|------|
| 機能要件 | [`docs/requirements/functional.md`](requirements/functional.md) | F-01〜F-20 のユースケース・機能詳細・画面遷移・エラー動作（F-16 アプリの更新・F-20 ライセンスの有効化・定期確認を含む） |
| 非機能要件 | [`docs/requirements/non-functional.md`](requirements/non-functional.md) | セキュリティ・外部通信（ousiass-license を含む）・性能・同期・配布（nightly と正式版・Mac の署名と公証。NF-D01〜D07）・テスト方針 |
| アーキテクチャ設計 | [`docs/architecture/overview.md`](architecture/overview.md) | Wails v3＋Go＋Vue の構成、レイヤー、実行モデル（§5.1 ousiass-license 経由の更新・§5.2 ライセンス）、通信フロー |
| ER / データモデル | [`docs/architecture/er.md`](architecture/er.md) | SQLite のテーブル定義（メタデータ・スニペットのみ）、インデックス、保持ルール |
| バインディング仕様（API 仕様） | [`docs/api/endpoints.md`](api/endpoints.md) | Go↔フロントのバインディング契約、エラーコード、送信確認トークン、外部 API 利用 |
| コンポーネント設計 | [`docs/components/overview.md`](components/overview.md) | Go／Vue のコンポーネント責務・依存・ショートカット・要件対応表 |
| MCP 連携とログ | [`docs/mcp.md`](mcp.md) | 内蔵 MCP サーバー（既定オフ・トークン必須・送信なし）の設定・ツール、ログの場所・形式・伏せ処理 |
| 環境構築 | [`docs/environment/setup.md`](environment/setup.md) | 開発ツール・bun 固定・CI（ubuntu／windows）・Biome／golangci-lint・Linterly・Lefthook。Android のビルドは [`android.md`](environment/android.md) |
| Android ビルド | [`docs/environment/android.md`](environment/android.md) | Android 版（APK／AAB）のビルド・署名・版番号・CI・Windows 版との機能差・資格情報の保管・画面・E2E。調査資料: [試作と調査の結果](environment/android-investigation.md)・[Google Play 配布の準備](environment/android-play-distribution.md)・[libc 上流への報告文](environment/android-libc-upstream.md) |
| Windows 実機の確認 | [`docs/environment/windows-verification.md`](environment/windows-verification.md) | Windows 実機・実 Gmail での確認手順 |

## マイルストーン / リリース計画

`main` の CI が通るたびに、既存の正式版タグ（`vX.Y.Z`）の最大の patch に 1 を足した版の nightly（`vX.Y.Z-nightly.YYYYMMDD`。同じ日の 2 回目以降は `.2`・`.3`）を GitHub Releases に prerelease として出す。正式版は、`vX.Y.Z` のタグの push か Run workflow のときだけ作り、ousiass-license に登録して配る（詳細は [環境構築 §4.2](environment/setup.md#42-releaseyml)）。「含むもの」の機能は、この継続的なリリースで順に届ける。

- 正式版は v0.1.58 まで GitHub Releases に出していた。以降の正式版は ousiass-license だけで配る
- minor／major を上げる手順は定めていない

## 用語集

| 用語 | 定義 |
|------|------|
| 統合受信箱 | 全アカウントの受信を 1 つにまとめた一覧 |
| BYO OAuth | 利用者が自分の Google Cloud で OAuth クライアントを作って使う方式 |
| CASA | Gmail 制限付きスコープを使うアプリに Google が求めるセキュリティ評価 |
| 受信アカウント | スレッドを受信した側の Gmail／Workspace アカウント。返信の送信元は常にこれ |
| ousiass-license | Ousiass のライセンス基盤（本番 `https://license.ousiass.com`・staging `https://license-staging.ousiass.com`）。本製品（製品 ID `nefos-inbox`）のライセンスの有効化・確認と、正式版の更新ファイルの配信を受け持つ。購入・キーの発行・支払いもここにあり、本製品は持たない（F-20） |
| nightly | `main` の CI が通るたびに GitHub Releases へ出す prerelease（`vX.Y.Z-nightly.YYYYMMDD`）。ousiass-license には登録せず、nightly を入れた人は自動では更新されない。自動アップデートで配るのは正式版（`vX.Y.Z`）だけ（NF-D03） |
| バインディング | Wails が公開する Go 関数。フロントエンドから呼び出す |

## 改訂履歴

| 版 | 日付 | 変更内容 | 変更理由 |
|----|------|---------|---------|
| 1.0 | 2026-11-02 | 新規作成。ドキュメントマップを確定し、スコープの未決事項を反映 | 初版（ひな型 0.1 をもとに作成） |
| 1.1 | 2026-11-02 | ドキュメントマップに環境構築を追加 | env-setup の実施 |
| 1.2 | 2026-11-03 | ドキュメントマップに MCP 連携とログを追加 | #14 |
| 1.3 | 2026-11-03 | AI 下書きに ChatGPT プラン（Sign in with ChatGPT）とモデル一覧からの選択を追記（詳細は各設計書の履歴） | #75、#76 |
| 1.4 | 2026-11-06 | スコープに、スレッドの AI 要約と AI への質問を追記（詳細は各設計書の履歴） | #206・#207 |
| 1.5 | 2026-11-06 | ドキュメントマップの機能要件の範囲を F-01〜F-15 から F-01〜F-18 に直した（F-16 の漏れの補正を含む） | #206・#207 |
| 1.6 | 2026-11-13 | ドキュメントマップを F-01〜F-19 にし、Android ビルド・Windows 実機の確認（`android-*.md`・`windows-verification.md`）を追加。スコープに Inbox Zero（F-19）を追加し、Windows の自動アップデートを明記、「含まないもの」を Android・macOS の試験版のみとする記述（NF-D06）に直した。システム全体像に TypeSafe AI を追加 | 現状（F-19・Android／macOS の試験版・F-16・文書構成）との食い違いの解消（#326。TypeSafe AI は #323） |
| 1.7 | 2026-11-14 | スコープの Inbox Zero を、選んだ AI と端末内の返信済み・カレンダー判定で不要なメールを選ぶ形に直した | #377 |
| 1.8 | 2026-11-15 | スコープの Inbox Zero で、端末内の判定を返信済みだけにし、カレンダーの招待・通知は選んだ AI が判定する形に直した | #377 |
| 1.9 | 2026-11-30 | スコープに、迷惑メールの閲覧・受信箱へ戻す・報告を追加。「含まないもの」の迷惑メール報告を外した（完全削除は引き続き含まない） | #479 |
| 1.10 | 2026-11-28 | スコープの見出しから「（v0.1.0）」を外し、マイルストーン／リリース計画を、`main` へのマージごとに patch を上げて自動でリリースする実態（環境構築 §4.2）に直した | #464 |
| 1.11 | 2026-12-13 | スコープに、ライセンスの有効化・定期確認（F-20）と ousiass-license 経由のアプリの更新（F-16）、macOS の署名・公証を足し、「含まないもの」（Android は GitHub の nightly のみ・利用の制限はしない・購入と発行は ousiass-license 側）、ライセンス・配布（nightly と正式版の 2 本立て）、システム全体像、ドキュメントマップ、マイルストーン、用語集（ousiass-license・nightly）を直した | ousiass-license 連携（#558・#559） |
