# 環境構築

> 関連: [プロジェクト概要](../overview.md) / [アーキテクチャ設計](../architecture/overview.md) / [コンポーネント設計](../components/overview.md) / [非機能要件 §10](../requirements/non-functional.md)

本書は開発環境・CI・lint／format・Git Hooks の方針を定める。本書の設定ファイル（`.golangci.yml`、`.linterly.yml`、`biome.json`、`lefthook.yml`、`sqlc.yaml`、`Taskfile.yml`、`.github/workflows/*`）はいずれもリポジトリに存在する。ツールのバージョンは `go.mod`・`frontend/package.json`・`ci.yml` の `env`（`WAILS_VERSION` など）で固定しており、本書では数値を重ねて断定しない（開発機の確認値は参考として示す）。

## 1. 概要

| 項目 | 採用 |
|------|------|
| バックエンド | Go 1.26 系（開発機の確認値: go1.26.12）。`go.mod` の `go` 行で下限を固定（標準ライブラリの脆弱性修正を含むパッチ版。CI・リリースの `setup-go` もこの版を入れる。上げるときは `govulncheck`（§4.1 の `vulncheck`）の結果に合わせる） |
| デスクトップ基盤 | Wails v3（バージョンは `go.mod` で固定） |
| フロントエンド | Vue 3＋TypeScript＋Vite＋Pinia |
| **パッケージマネージャ** | **bun 固定**（開発機の確認値: 1.3.14）。`npm`／`yarn`／`pnpm`／`npx` は使わない。ロックファイルは `bun.lock` のみコミットする |
| ローカル DB | SQLite（`modernc.org/sqlite`、CGO なし）。sqlc＋goose |
| Go の lint／format | golangci-lint（gofmt／goimports を含む） |
| フロントの lint／format | Biome のみ（型検査は `vue-tsc`） |
| 行数管理 | Linterly |
| Git Hooks | Lefthook |
| タスクランナー | Taskfile（Wails v3 の標準。テンプレートの `npm` 呼び出しは `bun` に置換する） |
| CI／配布 | GitHub Actions。nightly は GitHub Releases の prerelease、正式版は ousiass-license（更新ファイルは R2。§4.2） |
| Swagger／OpenAPI | **対象外**（HTTP API を持たない。契約は [バインディング仕様](../api/endpoints.md)） |

## 2. ディレクトリ構造

[アーキテクチャ設計 §4 ディレクトリ構成](../architecture/overview.md#ディレクトリ構成目安) を正とする。本書で追加する設定ファイルは次のとおり。

```
nefos-inbox/
├─ .github/actions/build-installer/  # exe とインストーラーを作る共通手順（CI・リリースで共用）
├─ .github/actions/setup-android/    # JDK・Android SDK・NDK の用意（ci.yml の android ジョブと release.yml で共用。§4.1）
├─ .github/actions/build-android-apk/  # Android の release APK を作る共通手順（CI・リリースで共用。android.md §8）
├─ .github/actions/build-macos/      # macOS の .app と zip を作る共通手順（CI・リリースで共用。署名・公証はリリースだけ。§4.4）
├─ .github/scripts/          # リリースのスクリプト一式とそのテスト（release-plan.sh・next-nightly-tag.sh・check-release-names.sh・check-update-pubkey.sh・sign-update-file.sh・r2-put.sh・register-release.sh と、curl-config.sh・fake-curl.sh。release-scripts_test.sh がまとめて流す。§4.2）、taskfile-version_test.sh（Taskfile の版の展開のテスト）、test-installer.ps1（インストーラーの検証）、gen-notice.ts（NOTICE の生成・検査。§4.3）、prepare-android-signing.sh（APK の署名鍵の選択）とそのテスト
├─ .github/macos/            # macOS の署名用の一時キーチェーンのスクリプト（macos-keychain.sh）とそのテスト（macos-keychain_test.sh。release-scripts_test.sh が流す。Linterly のディレクトリの行数の上限のため scripts/ とは分ける。§4.4）
├─ .github/workflows/        # ci.yml, release.yml（nightly・正式版の入口）, release-macos.yml・release-update.yml（release.yml から呼ぶ。§4.2）, android-e2e.yml（手動実行のみの Android E2E）
├─ build/windows/nsis/       # project.nsi（NSIS インストーラー定義）
├─ build/darwin/             # macOS 版（.app）の Info.plist・アイコン・Taskfile・署名（sign.sh）・公証（notarize.sh）（§4.4）
├─ build/android/            # Android 版の Gradle プロジェクト・Taskfile・検査スクリプト（android.md。テンプレートからの変更点は CUSTOMIZATIONS.md）
├─ .golangci.yml
├─ .linterly.yml
├─ .editorconfig
├─ biome.json
├─ lefthook.yml
├─ sqlc.yaml
├─ Taskfile.yml              # Wails v3 テンプレート由来。bun に置換
└─ frontend/
   ├─ package.json
   └─ bun.lock
```

## 3. 開発環境セットアップ

### 3.1 必要なツール

| ツール | 用途 | 入手 |
|--------|------|------|
| Go（1.26 系） | ビルド・テスト | https://go.dev/dl/ |
| bun | フロントのパッケージ管理・スクリプト実行・テスト（`bun test`） | https://bun.sh |
| Wails v3 CLI（`wails3`） | 開発サーバー・ビルド・パッケージ・バインディング生成 | `go install github.com/wailsapp/wails/v3/cmd/wails3@<固定バージョン>` |
| sqlc | クエリのコード生成 | `go install github.com/sqlc-dev/sqlc/cmd/sqlc@<固定バージョン>` |
| golangci-lint | Go の lint／format | 公式インストール手順に従う |
| Lefthook | Git Hooks | `go install github.com/evilmartians/lefthook@<固定バージョン>` |
| Task | タスクランナー | `go install github.com/go-task/task/v3/cmd/task@<固定バージョン>` |
| Linterly | 行数チェック | `bun add -D @linterly/cli`（`bunx linterly` で実行） |
| Xcode コマンドラインツール（macOS） | macOS の `.app`・zip の作成（`task package`。cgo・`codesign`・`ditto`・`PlistBuddy`）。macOS 上でだけ作る（Linux・Windows からのクロスビルドはしない）。CI の macos-latest ではランナーに入っている | `xcode-select --install` |
| NSIS（`makensis`） | Windows インストーラーの作成（`task package`）。CI の windows-latest ではイメージに入っていればそれを使い、無ければ `choco install nsis --version=3.11`。使った版はビルドログの `makensis -VERSION` に出る | https://nsis.sourceforge.io/ |

- goose はマイグレーションを `embed` してアプリ起動時に適用するため、**開発には CLI を必須としない**（SQL の雛形作成に使う場合のみ任意で導入）
- Windows では WebView2 ランタイムが必要（Windows 11 は標準搭載）
- 動作保証の対象は Windows。Linux／macOS の開発機では Go の単体テスト・フロントのテスト・lint は実行できるが、アプリの実行確認は Windows で行う

### 3.2 初回セットアップ

```bash
git clone https://github.com/ousiassllc/nefos-inbox.git
cd nefos-inbox
bun install --cwd frontend      # フロントの依存
go mod download                 # Go の依存
lefthook install                # Git Hooks を有効化
task generate                   # sqlc とバインディングを生成
task dev                        # 開発サーバー（wails3 dev）
```

### 3.3 主なタスク（`Taskfile.yml`）

| タスク | 内容 |
|--------|------|
| `task dev` | `wails3 dev`（フロントは `bun run dev`）。版は `-X` なしで `main.go` の既定値 `0.0.0`（§4.3 版番号） |
| `task build` | `wails3 build`（Windows・macOS では実行中の OS 向けの成果物。`VERSION=X.Y.Z` で版を埋め込む。既定は `0.0.0`） |
| `task package` | `wails3 package VERSION=X.Y.Z`（Windows: `build` のあと NSIS で `bin/nefos-inbox-vX.Y.Z-windows-amd64-setup.exe` を作る。§4.3。macOS: `bin/Nefos Inbox.app`〔環境変数 `MACOS_SIGN_IDENTITY` があれば Developer ID 署名・公証・staple、無ければ ad-hoc 署名〕と `bin/nefos-inbox-vX.Y.Z-macos-<arch>.zip` を作る。nightly は `VERSION=X.Y.Z-nightly.YYYYMMDD[.N]`。`ARCH=arm64`〔既定は実行中の Mac〕／`amd64`。§4.4） |
| `task generate` | `sqlc generate` と `wails3 generate bindings` |
| `task lint` | `golangci-lint run`、`bunx biome ci`、`bun run typecheck`、`bunx linterly check` |
| `task fmt` | `golangci-lint fmt`、`bunx biome format --write` |
| `task test` | `go test ./...`、リリースのスクリプトのテスト（`bash .github/scripts/release-scripts_test.sh`。§4.2）、`bun test`（`frontend/` で実行） |
| `task check` | `generate` の差分なし確認＋`lint`＋`test`（CI と同等） |
| `task android:package` ほか | Android 版（APK／AAB）。手順・署名・版番号・CI は [Android ビルド](android.md) |

- `frontend/package.json` の `scripts`: `dev`、`build`（`vue-tsc --noEmit && vite build --mode production`）、`build:dev`（`vue-tsc --noEmit && vite build --minify false --mode development`。`build/Taskfile.yml` が `DEV=true` のときに使う）、`typecheck`（`vue-tsc --noEmit`）。テストは `frontend/` で `bun test` を直接実行する（`vitest` は使わない）
- Wails v3 のテンプレートが `npm`／`npx` を呼ぶ箇所（`Taskfile.yml`、`build/` 配下のタスク）は、すべて `bun`／`bunx` に置換する

### 3.4 秘密情報

- リポジトリ・CI に OAuth クライアントの Client ID／Secret、AI の API キー、トークンを置かない。これらは利用者が実行時に入力し、資格情報ストアに保存する（[NF-S01](../requirements/non-functional.md#1-セキュリティ)）
- CI は Gmail・AI への実通信を行わない。外部クライアントはインターフェース越しのフェイクでテストする（[NF §10](../requirements/non-functional.md)）。PR の CI（`ci.yml`）で使うシークレットは `GITHUB_TOKEN` のみ。リリース CI（`release.yml`）だけが、Environment・リポジトリの Secrets を使う（名前の一覧は §4.2.1。値はコード・docs・ログに書かない）

## 4. CI/CD

### 4.1 `ci.yml`

- トリガー: `pull_request`、`workflow_call`（`release.yml` から呼ぶ）。`main` への push・タグの push・Run workflow は `release.yml` 経由で実行する（§4.2）。`concurrency` は PR 番号ごと（同じ PR の古い実行はキャンセルする）。`release.yml` からの呼び出しは run ごとに別のグループで、キャンセルしない（`ref` でグループを分けると、同じ ref の nightly と正式版が互いの CI を取り消す）

```mermaid
flowchart LR
  L[lint<br/>ubuntu] --> B[build<br/>windows]
  T[test<br/>ubuntu + windows] --> B
  A[android<br/>ubuntu・PR のみ]
  M[macos<br/>macos-latest・PR のみ]
  V[vulncheck<br/>ubuntu]
```

| ジョブ | 実行環境 | 内容 |
|--------|----------|------|
| `lint` | ubuntu-latest | `go mod tidy -diff`、`golangci-lint run`、**android タグ側の Go lint**（`GOOS=android`・CGO なしの `golangci-lint run`）、**windows タグ側の Go lint**（`GOOS=windows`・`GOARCH=amd64`・CGO なしの `golangci-lint run`）、**e2e タグ側の Go lint**（`CGO_ENABLED=0 golangci-lint run --build-tags purego,e2e`。`.golangci.yml` の `build-tags` を上書きするので `purego` も付ける）、`bunx biome ci`、`vue-tsc --noEmit`、`bunx linterly check`、**生成物の差分検査**（`sqlc generate` と `wails3 generate bindings` のあと `git diff --exit-code`）、**`NOTICE` の最新性検査**（`bun .github/scripts/gen-notice.ts --check`。§4.3） |
| `test` | マトリクス: ubuntu-latest／windows-latest | `go vet ./...`、`go test ./...`（両 OS）、`go test -race ./internal/...`（ubuntu のみ。`-race` は cgo が要るのでこのステップだけ `CGO_ENABLED=1`・`-tags=purego`）。`bun test`（フロント、`frontend/` で実行）は ubuntu のみ（OS 非依存のため）。ubuntu のみで、E2E 用ビルドタグ（`e2e`）の Go コードの検査（`CGO_ENABLED=0`・`-tags=purego,e2e` の `go vet ./internal/e2e/... .` と `go test ./internal/e2e/...`。エミュレーターは使わない。[Android ビルド §8](android.md)）、シェルスクリプトの単体テスト 4 本、Android ランチャーアイコンの検査も走らせる。単体テスト 4 本: リリースのスクリプト一式（`.github/scripts/release-scripts_test.sh`。nightly のタグ決め・種別の判定・Secret の名前と公開鍵の確認・更新ファイルの署名・R2・登録。curl は偽物で、ネットワークには出ない。§4.2）、Taskfile の版（正式版・nightly）の展開（`.github/scripts/taskfile-version_test.sh`。§4.3 版番号。`wails3` を入れてから実行）、Android の `libwails.so` の 16KB アライン検査（`build/android/scripts/check-elf-align_test.sh`。[Android ビルド](android.md)）、Android 署名鍵の選択（`.github/scripts/prepare-android-signing_test.sh`。`keytool` のため JDK 17 を入れてから実行）。アイコンの検査: ランチャーアイコンの PNG が元の SVG の書き出し結果と一致するか（`build/android/scripts/gen-icons.py --check` と `gen_icons_test.py`。Chrome・Pillow が要る。[Android ビルド §6.2](android.md)） |
| `vulncheck` | ubuntu-latest | `govulncheck ./...`（`CGO_ENABLED=0`・`-tags=purego`。バージョンは `env` の `GOVULNCHECK_VERSION`）。コードから到達できる標準ライブラリ・依存の既知の脆弱性があると失敗する |
| `android` | ubuntu-latest | `pull_request` のみ（`release.yml` からの呼び出しでは動かさない）。release APK（arm64）と AAB を作って検査し、アーティファクトに上げる（使い捨ての署名鍵。PR のコードに固定鍵を渡さないので、Secrets は使わない。[Android ビルド §8](android.md)） |
| `build` | windows-latest | `needs: [lint, test]`。`wails3 package` でインストーラーを作り（版 `0.99.1` と `0.99.2` の 2 つ）、`.github/scripts/test-installer.ps1` で **インストール → 起動中の上書き拒否 → 上書き → アンインストール** を実機で検証する（§4.3）。新しい方のインストーラーを Actions のアーティファクトに保存 |
| `installer-arm64` | windows-11-arm（ARM64 の実機） | `needs: build`。`build` の x64 の成果物で、同じ `test-installer.ps1` と、exe の 15 秒の起動確認を通す（#13。§4.3「ARM64 の扱い」） |
| `macos` | macos-latest（マトリクス: `arm64`／`amd64`） | `pull_request` のみ（`release.yml` からの呼び出しでは動かさない。署名・公証は Environment `release` の秘密が要るので、PR では行わない）。`.github/actions/build-macos` で `.app`（ad-hoc 署名）と zip を版 `0.99.1` で作って検査し（§4.4）、zip をアーティファクトに上げる。`arm64` は起動して 10 秒生きていることも確認する（`amd64` は arm64 ランナーでのクロスビルドなので起動しない） |

補足: `.github/workflows/android-e2e.yml`（`workflow_dispatch` のみ。PR の CI には含めない）が、KVM つきの x86_64 エミュレーター（API 35）で Android の E2E を回す（手動実行で通ることを確認済み。実機の arm64 は未確認）。手順と位置づけは [Android ビルド §17](android.md#17-実機エミュレーターでの-e2ewebview-のクラッシュ対策性能90)。

- セットアップ: `actions/setup-go`（`go.mod` のバージョン。Go のモジュール・ビルドキャッシュは既定で効く）、`oven-sh/setup-bun`（bun 1.3.14 を固定）、`bun install --frozen-lockfile`。フロントの依存は明示的にキャッシュしない
- 生成物の差分検査: `wails3 generate bindings` は Linux でも動く。ただし GTK ヘッダが無い環境では cgo を使う既定の Linux バックエンドをビルドできないため、`CGO_ENABLED=0` と `-tags purego`（Wails v3.1.0 の CGO なし Linux バックエンド）を付ける。Go の lint・vet・test も ubuntu では同じ設定で実行する（Windows 向けビルドには影響しない）。

### 4.2 `release.yml`

リリースの CI。配布は **nightly**（GitHub Releases の prerelease）と**正式版**（ousiass-license だけ）の 2 本立て（[NF-D01](../requirements/non-functional.md#8-配布更新)・NF-D07）。種別・タグ・版・ビルドするコミットは `plan` ジョブが決める（`.github/scripts/release-plan.sh`）。workflow は 3 本に分けてある（`release.yml` の本体、Mac の `release-macos.yml`、正式版の登録の `release-update.yml`。どちらも `release.yml` から `workflow_call` で呼ぶ）。

| 入口 | 種別 | 内容 |
|------|------|------|
| `main` への push（PR のマージ） | nightly | `plan` が `.github/scripts/next-nightly-tag.sh` で `vX.Y.Z-nightly.YYYYMMDD`（日付は UTC。同じ日の 2 回目以降は `.2`・`.3`。`X.Y.Z` は既存の正式版タグ〔`vX.Y.Z`。`-rc1` や nightly は数えない〕の最大の patch +1。正式版が 1 つも無ければ `v0.1.0`）を決める。そのコミットに nightly のタグが既にあれば同じタグ（再実行）、より新しい nightly か正式版に含まれる古いコミットなら何もしない。タグは GitHub Release を作るときに付く |
| タグ `v*` の push | 正式版 | `^v[0-9]+\.[0-9]+\.[0-9]+$` のタグだけ。それ以外の形（`-rc1` など）の push は何もしない。タグのコミットは `origin/main` の履歴にあること（無ければ失敗） |
| Run workflow（`workflow_dispatch`） | 正式版 | `tag` に既存の正式版タグを入れ、**Use workflow from でも同じタグを選ぶ**（ref の先頭とタグのコミットが違うと失敗する。別のコミットの CI を通して出さないため）。`tag` を空にすると、選んだ ref の先頭のコミット（`main` の履歴にあること）に、最大の正式版タグの patch +1 のタグを `create-tag` ジョブが付ける（ビルドが成功したあと、R2 に置く前） |

`main` への push で動くのは nightly だけ。正式版は上の 2 つだけで、`main` に入るたびには作らない。nightly のタグ（`-nightly.`）の push では何もしない（GITHUB_TOKEN で付けたタグの push は workflow を起動しないので、二重には出ない）。

```mermaid
flowchart LR
  P[plan] --> C[ci<br/>lint・test・build]
  P --> PF[preflight<br/>正式版のみ]
  C --> W[build-windows]
  PF --> W
  C --> A[android<br/>nightly のみ]
  W --> N[nightly-release<br/>nightly のみ]
  A --> N
  N --> M[build-macos<br/>release-macos.yml]
  PF --> M
  M --> T[create-tag<br/>Run workflow・tag 空のみ]
  W --> T
  T --> U[update-release<br/>release-update.yml<br/>staging → production]
```

（`build-macos` は、nightly では `nightly-release` が成功したあと、正式版では `ci`・`preflight` が成功したあとに動く。`create-tag`・`update-release` は正式版だけ。）

- **ci**: 呼び出したコミットで `ci.yml`（§4.1。lint・test・Windows のインストーラーの検証まで）を必ず通す。`android`・`macos` ジョブは PR 用で、ここでは動かない。落ちたらリリースは作らない。
- **nightly の成果物**（すべて 1 つの Release に付く。1 つでも作れなければ Release を作らない）: Windows インストーラー `nefos-inbox-<タグ>-windows-amd64-setup.exe`（署名なし。NF-D02）、Android の APK `nefos-inbox-<タグ>-android-arm64.apk`（固定鍵で署名。[Android ビルド §8](android.md)）、`NOTICE`、`SHA256SUMS.txt`。Windows と Android がそろったら `nightly-release` が Release を作り（`gh release create --prerelease --latest=false`。Release が既にある場合〔再実行〕は、タグが同じコミットを指すときだけ成果物を上書きし、別のコミットなら失敗させる）、そのあとに `build-macos` が `nefos-inbox-<タグ>-macos-arm64.zip`（Developer ID で署名・公証・staple した .app の zip。§4.4）と `SHA256SUMS.txt` の行を足す（macOS は **arm64 だけ**。Mac が止まっても Windows・Android の nightly は出る）。ousiass-license には登録せず、nightly を入れた人は自動では更新されない。旧名 `hitomado-*-setup.exe` の添付は外した。
- **正式版の更新ファイル**: Windows `nefos-inbox-<X.Y.Z>-windows-amd64-setup.exe`（署名なし）と macOS `nefos-inbox-<X.Y.Z>-darwin-arm64.zip`（staple 済みの .app を `ditto -c -k --keepParent` で固めたもの）。名前に `v` は付けない。Android は ousiass-license の対象外で、正式版では作らない。`build-windows`・`build-macos` が artifact（`update-windows`・`update-macos`。7 日残る）で `update-release` に渡す。
- **更新ファイルの署名・R2・登録**（`release-update.yml`。`update` ジョブ。**staging → production の順に 1 つずつ**〔`max-parallel: 1`・`fail-fast`。staging が失敗したら production は動かさない〕、環境ごとに別の鍵・バケット・トークン）: ① 各ファイルを `UPDATE_SIGNING_KEY`（Ed25519 の秘密鍵、PKCS#8 の PEM）で署名する（`sign-update-file.sh`。署名対象は `ousiass-update/v1`・製品 ID・版・OS・arch・SHA-256 の 6 行）② R2 に `nefos-inbox/<X.Y.Z>/<os>-<arch>/<ファイル名>` で置く（`r2-put.sh`。置く前に HEAD で確かめ、同じキーが既にあれば上書きせず失敗する）③ すべて置けてから、ousiass-license に `POST /admin/v1/releases` を 1 回送る（`register-release.sh`。登録した時点で公開される。201 以外は応答の `error.code` だけを出して失敗する）。製品 ID は `nefos-inbox`、配る OS・arch は `windows/amd64` と `darwin/arm64`。**正式版は GitHub Release を作らない**（ousiass-license だけで配り、GitHub に置くのは nightly だけ）。
- **失敗した版は新しい版番号で出し直す**: 登録済みの版・R2 に置いたファイルは上書きできない（ousiass-license は 409 を返す）。片方の環境だけ登録できた場合も同じ。タグを打ち直さず、次の patch の `vX.Y.Z` を出す。Windows・macOS のビルドや署名の途中で落ちて、まだ R2 に何も置いていないときは、同じ run を再実行してよい。
- **直列化**: nightly は `concurrency: release-nightly`（`cancel-in-progress: false`）で 1 本ずつ実行し、同時にマージされても版番号がぶつからない。待機中の run は最新の 1 本だけが残り、間に挟まったコミットは単独の nightly にならず次の nightly に含まれる。正式版は run ごとに別のグループで、nightly の待機に置き換えられない。`update` は同じ版・同じ環境を同時に動かさない。Mac のジョブには 90 分の `timeout-minutes` がある（公証の待ち 30 分を含む）。
- **権限**: 既定は `contents: read`。`contents: write` は、nightly の Release を作る `nightly-release`・Release に足す `build-macos`・`create-tag` だけ。秘密は、それを使うステップの `env` にだけ渡す（job 全体には置かない）。R2・ousiass-license の認証は `curl -K -`（標準入力で設定を渡す）で、コマンドライン・ログ・artifact に出さない。Mac の証明書・API キーは一時キーチェーン・一時ファイルに置き、終わりに必ず消す（`macos-keychain.sh`。§4.4）。
- **ランナー**: `ubuntu-latest`（`plan`・`preflight`・`android`・`nightly-release`・`create-tag`・`update`）、`windows-latest`（`build-windows`）、`macos-latest`（Apple シリコン。`build-macos`）。self-hosted は使わない。
- **スクリプトのテスト**: `.github/scripts/release-scripts_test.sh` が、`next-nightly-tag`・`release-plan`・`check-release-names`・`check-update-pubkey`・`sign-update-file`・`r2-put`・`register-release`・`macos-keychain` の各 `_test.sh` を流す（CI の `test` ジョブと `task test`）。R2・ousiass-license への通信は、PATH の先頭に置く偽の `curl`（`fake-curl.sh`）に差し替えて記録を検査する（ネットワークに出ない）。`macos-keychain_test.sh` は偽の `security`・`curl` で、中間証明書と検索リストがそろったときだけ Developer ID Application が有効になる実機の挙動を再現する。Taskfile の版の展開は `taskfile-version_test.sh`（§4.3 版番号）。

#### 4.2.1 Secrets・Variables・Environments の名前

値はコード・docs・ログ・PR に書かない（public リポジトリ）。名前だけを定める。**GitHub の Environment `staging`・`production`・`release` と Secret・Variable は、悠太さんが作る**（実装の PR は作らない・書き換えない）。

| 置き場所 | Secret | Variable | 使う workflow・ステップ |
|----------|--------|----------|------------------------|
| Environment `staging`・`production`（それぞれ別の値） | `UPDATE_SIGNING_KEY`（Ed25519 の秘密鍵。PKCS#8 の PEM）・`UPDATE_SIGNING_KID`（`upd-nefos-inbox-<年>-<世代>`）・`R2_CI_ACCESS_KEY_ID`・`R2_CI_SECRET_ACCESS_KEY`・`CF_ACCESS_CLIENT_ID`・`CF_ACCESS_CLIENT_SECRET`・`ADMIN_API_TOKEN` | `LICENSE_BASE_URL`（`https://license-staging.ousiass.com`／`https://license.ousiass.com`）・`R2_ACCOUNT_ID`・`R2_BUCKET`（`ousiass-updates-staging`／`ousiass-updates-production`） | `preflight`（名前の確認・公開鍵の確認）、`release-update.yml`（署名・R2・登録） |
| Environment `release` | `MACOS_CERTIFICATE_P12_BASE64`・`MACOS_CERTIFICATE_PASSWORD`・`APPLE_API_KEY_P8_BASE64` | `APPLE_API_KEY_ID`・`APPLE_API_ISSUER_ID`・`APPLE_TEAM_ID` | `preflight`（正式版）、`release-macos.yml`（nightly・正式版の署名・公証） |
| リポジトリの Secrets（今のまま） | `ANDROID_KEYSTORE_BASE64`・`ANDROID_KEYSTORE_PASSWORD`・`ANDROID_KEY_ALIAS`・`ANDROID_KEY_PASSWORD` | — | `release.yml` の `android`（nightly。[Android ビルド §4.1](android.md#41-リリースの固定鍵github-secrets310)） |

- `ADMIN_API_TOKEN` は staging にも staging 専用の値を置く（ousiass-license の setup.md は production だけと書くが、staging へも登録するため両方に置く）。
- `UPDATE_SIGNING_KID` は Secret のため、Actions のログでは kid が `***` と伏せ字になる（`check-update-pubkey.sh` の失敗メッセージもそのため。kid は鍵を作った人が知っている）。
- アプリ側の環境変数 `NEFOS_LICENSE_ENV`（空・`production`＝本番、`staging`＝staging、それ以外＝基盤を使えない）で、接続先とリース用・更新用の鍵の表を切り替える（NF-D08）。リリース CI は使わない。

**値が無いときの振る舞い（スキップせず失敗する）**

| 場面 | 振る舞い |
|------|----------|
| 正式版 | 最初の `preflight`（`staging`・`production`・`release` の 3 環境を並べて確かめる。`fail-fast` を切ってあるので 1 回で全部見える）が、足りない名前（Secret・Variable）と、形の正しくない Variable（`LICENSE_BASE_URL`・`R2_ACCOUNT_ID`・`R2_BUCKET`）を**全部並べて**失敗する（`check-release-names.sh`。値は出さない。空白だけの値も「無い」）。何もビルドしない |
| 正式版 | `UPDATE_SIGNING_KEY` から作った公開鍵と `UPDATE_SIGNING_KID` が、アプリに埋め込む表 `internal/licensing/updatekeys.go` の該当環境（`stagingUpdateKeys`・`productionUpdateKeys`）に無ければ、`preflight` が失敗する（`check-update-pubkey.sh`。アプリが検証できない版を登録しない）。表は今は両方空なので、鍵を作って ousiass-license の管理画面 A-07 に登録したあと、同じ値を表に入れる PR を先にマージする。1 行 1 鍵 `"<kid>": "<base64>",` の書式を変えない（CI が grep で読む） |
| nightly | Mac の署名・公証の Secret・Variable（Environment `release`）が足りなければ、`build-macos` が失敗する（ad-hoc 署名の成果物を黙って出さない）。Windows・Android の nightly は Mac と別のジョブなので出る |
| nightly | Android の固定鍵の Secrets が無い・一部だけのときは `android` が失敗し、その nightly の Release は作られない（[Android ビルド §4.1](android.md#41-リリースの固定鍵github-secrets310)） |
| どちらも | R2・ousiass-license の通信エラー、HEAD で既にある（200）、登録が 201 以外は失敗する（リトライしない）。失敗した版は新しい版番号で出し直す |

#### 4.2.2 悠太さんの作業

実装の PR とは別に、次を悠太さんが行う（それまで正式版の CI は止まる。nightly は Windows・Android は出るが、Mac は署名の値が無いので失敗する）。

1. **更新用の Ed25519 鍵**: 鍵ペアを作る（秘密鍵は PKCS#8 の PEM。例: `openssl genpkey -algorithm ed25519`）。kid を `upd-nefos-inbox-<年>-<世代>` で決める。公開鍵（32 バイトを標準 base64）を ousiass-license の管理画面 A-07 に登録する。秘密鍵と kid を Environment `staging`・`production` の Secret `UPDATE_SIGNING_KEY`・`UPDATE_SIGNING_KID` に入れる（環境ごとに別の鍵にする）。同じ公開鍵の行を `internal/licensing/updatekeys.go` の該当環境の表に入れる PR を出す。
2. **R2**: バケット `ousiass-updates-staging`・`ousiass-updates-production` と、そのバケットだけに書き込み・読み取り（HEAD）できる CI 用の API トークンを用意し、Environment の `R2_CI_ACCESS_KEY_ID`・`R2_CI_SECRET_ACCESS_KEY`・Variable `R2_ACCOUNT_ID`・`R2_BUCKET` に入れる。
3. **ousiass-license**: 製品 `nefos-inbox`（`update_platforms` は `windows/amd64,darwin/arm64`）を登録し、管理 API の Access サービストークン（`CF_ACCESS_CLIENT_ID`・`CF_ACCESS_CLIENT_SECRET`）と `ADMIN_API_TOKEN` を環境ごとに入れる。Variable `LICENSE_BASE_URL` を環境ごとに入れる。
4. **Apple**: Developer ID Application 証明書（.p12 を base64 にしたもの）とそのパスワード、App Store Connect の API キー（.p8 を base64 にしたもの・キー ID・Issuer ID）、Team ID を Environment `release` に入れる。
5. **Environment の Deployment branches を `main` と `v*` タグだけに制限する**（推奨。`staging`・`production`・`release` のすべて）。`workflow_dispatch` は任意のブランチから動かせるため、秘密を持つ環境を使えるコミットを、`main` と正式版のタグに絞る（`release-plan.sh` も、正式版のコミットが `main` の履歴にあることを確かめる）。nightly（`main`）・正式版（タグ、または `main` の Run workflow）はどちらもこの制限で動く。
6. Windows のコード署名は Microsoft の審査待ちで、今は行わない（署名できたら別の Issue で足す。フォローアップ）。Android は ousiass-license の対象外（フォローアップ）。

### 4.3 Windows インストーラー

配布物は NSIS（`build/windows/nsis/project.nsi`）で作る単一のインストーラー。Wails v3 が標準で提供する方式（`wails3 package` の既定）で、WebView2 ブートストラッパーの同梱もテンプレートに揃っている。MSIX は署名（証明書）が前提で、署名しない方針（NF-D02）と合わないため採らない。

| 項目 | 内容 |
|------|------|
| ファイル名 | `nefos-inbox-vX.Y.Z-windows-amd64-setup.exe`（nightly は `nefos-inbox-vX.Y.Z-nightly.YYYYMMDD[.N]-windows-amd64-setup.exe`。`NOTICE` と `SHA256SUMS.txt` を同じ nightly の Release に添付する。正式版の更新ファイルは `nefos-inbox-<X.Y.Z>-windows-amd64-setup.exe`〔`v` なし。R2 と ousiass-license に置く。§4.2〕）。Windows のコード署名はしない（NF-D02） |
| 権限・場所 | 利用者ごと（`RequestExecutionLevel user`）。既定 `%LOCALAPPDATA%\Programs\Nefos Inbox`（v0.1.46 までは `...\Programs\Hitomado`。上書き更新で替わる。下の「旧名の掃除」）。UAC は出ない |
| ショートカット | スタートメニュー（必須）。デスクトップは任意（インストーラーのコンポーネント選択。既定はオフ、サイレントでも作らない）。ファイル名は製品の表示名の `Nefos Inbox.lnk`（表示名に揃える） |
| タスクバーのアイコン | インストール・アンインストールの最後に `SHChangeNotify(SHCNE_ASSOCCHANGED)` でシェルのアイコンキャッシュの更新を促す（NSIS）。アプリは、メインウィンドウが表示されるたびに exe のアイコンリソース（ID 3）から `ICON_BIG`・`ICON_SMALL` を設定し直す（`internal/platform/windowicon_windows.go`）ので、上書き更新後に古いアイコンが残りにくい。ショートカット・プロセスへの AppUserModelID の付与は行わない（既存のピン留めを書き換えられず、付けると二重のボタンになる恐れが実機なしでは潰せないため。根拠と再検討の条件は [§4.3.2](#432-タスクバーのアイコンと-appusermodelid391)。#391）。実機での確認手順は [windows-verification.md の H](windows-verification.md#h-タスクバーのアイコンと-appusermodelid391) |
| 「アプリと機能」 | `HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\jp.ousias.hitomado`（表示名・版・発行元・`InstallLocation`・`UninstallString`）。このキー名を変えると別アプリ扱いになり、上書き更新できなくなる |
| 上書き更新 | 新しい版のインストーラーを実行するだけ。前回の `InstallLocation` に入り、exe と登録内容を置き換える。起動中の `nefos-inbox.exe` は置き換えられないため（実行中の exe を書き込みで開けるかで判定）、画面ありなら終了を促して再試行させ、サイレント（`/S`）なら何も変えずエラーコード 5 を設定して中止する（CI で終了コード 5 を確認。ウイルス対策ソフトが exe を一時的に掴んでいる間も同じ扱いになるため、少し待って再実行する）。自動アップデート（NF-D03）は同じインストーラーをサイレントで使う: `/S`（サイレント）・`/WAIT=秒`（サイレント実行のとき、起動中の `nefos-inbox.exe` の終了を最大その秒数〔上限 300〕待ってから上書きする。省略時は待たずに終了コード 5。CI の `test-installer.ps1` が両方を確かめる）・`/RELAUNCH`（成功後にインストール先の `nefos-inbox.exe` を起動する。`.onInstSuccess`）・`/D=パス`（最後の引数・引用符なし）。アプリは終了処理の最後にインストーラーを分離した子プロセスで起動してから終了する（[overview §5.1](../architecture/overview.md#51-自動アップデートwindows-版nf-d03)） |
| 旧名の掃除（表示名の変更、#399） | 製品の表示名は「Nefos Inbox」。「アプリと機能」のキー名（`jp.ousias.hitomado`）は変えない（変えると別アプリ扱いになり、上書き更新できなくなる）。exe 名・インストール先・データ・資格情報の名前の変更は、下の「旧名の掃除（内部名の変更、#402）」で扱う。表示名を変える前の版に上書きインストールすると、インストーラーが旧名の `HKCU\Software\Classes\AppUserModelId\Hitomado`（通知の登録。新しい登録 `...\AppUserModelId\Nefos Inbox` はアプリが起動時に作る）とスタートメニューの `Hitomado.lnk` を消す。旧名の `Hitomado.lnk` がデスクトップにあったときだけ、デスクトップに `Nefos Inbox.lnk` を作り直す（無かったときは作らない） |
| 旧名の掃除（内部名の変更、#402） | 内部の名前を `nefos-inbox`、フォルダ名を `Nefos Inbox` にそろえた。exe は `hitomado.exe` → `nefos-inbox.exe`、既定のインストール先は `%LOCALAPPDATA%\Programs\Hitomado` → `%LOCALAPPDATA%\Programs\Nefos Inbox`。上書きインストールのとき、インストーラーが旧名のものを片づける: 旧い場所（既定の旧名の場所に入っていたとき。利用者が別の場所を選んでいたときはその場所のまま）の `hitomado.exe`・`NOTICE.txt`・`uninstall.exe` とフォルダ（空になったときだけ）、スタートメニュー／デスクトップの `Hitomado.lnk`（デスクトップに旧ショートカットがあったときは `Nefos Inbox.lnk` を新しい exe 向けに作る。スタートメニューの `Nefos Inbox.lnk` は新しい exe へ張り替える）、旧名の通知用の登録、WebView2 のデータ置き場（`%APPDATA%\hitomado.exe` → `%APPDATA%\nefos-inbox.exe`。新しい側が既にあれば旧い側を消す）。「アプリと機能」の登録（キー名は同じ）は新しい `InstallLocation`・`UninstallString` に書き換わる。起動中の旧い `hitomado.exe`（v0.1.46 までのアプリが更新のために起動したインストーラーが待つ相手）も、`/WAIT=秒` の間は終了を待ち、終わらなければ終了コード 5 で中止する。データ（`%APPDATA%\Hitomado\` → `%APPDATA%\Nefos Inbox\`）と資格情報の引っ越しはインストーラーではなく、アプリが起動時に行う（§4.3.1） |
| 配布ファイル名の互換（#402） | v0.1.46 以前のアプリの自動アップデートは、Release の添付から `hitomado-vX.Y.Z-windows-amd64-setup.exe` を探していたため、同じ中身を旧名でも添付していた。v0.1.58 までの GitHub Releases での更新確認は、ousiass-license 経由の更新（NF-D03）に切り替えたので廃止し、旧名 `hitomado-*-setup.exe` の添付は外した（旧い版は新しい版へ追従できなくなる。利用者が悠太さんご自身だけなので、移行は用意しない）。新しい版のアプリは `nefos-inbox-…` の名前だけを扱う |
| 版番号 | `VERSION`（正式版は `X.Y.Z`、nightly は `X.Y.Z-nightly.YYYYMMDD[.N]`。タグから `v` を除いたもの）1 つから、`-X main.version`（アプリの表示・更新確認。VERSION そのまま。nightly は正式版でないとアプリが分かる）を作り、exe のファイルバージョン（`build/windows/info.generated.json` を `generate:syso` の前に書く。git 管理外）、インストーラーの表示と「アプリと機能」の `DisplayVersion`、macOS の `Info.plist`、Android の `versionName` には数値の `X.Y.Z`（`NUM_VERSION`。VERSION の先頭の数字 3 つだけを正規表現で切り出す。リソースは数字 3 つ以外を受け付けない）を入れる。インストーラーの名前は VERSION そのまま（`nefos-inbox-vX.Y.Z-nightly.YYYYMMDD-windows-amd64-setup.exe`）。この 2 つ以外の形はビルドを失敗させる。`VERSION` を渡さない場合の既定値は `0.0.0` で、ルートの `Taskfile.yml` の `includes`（`windows`・`darwin`・`android`）の `vars`（`APP_VERSION`・`NUM_VERSION`）に 1 か所だけ書く。展開は `.github/scripts/taskfile-version_test.sh` が `--dry` で確かめる（`1.0.73-nightly.20261213` の数値の版が `0.0.0` に落ちないこと。nefos-spec で起きた不具合の回帰テスト）（コマンドラインの `VERSION` は、各 Taskfile 先頭の `vars` からは見えず、`includes` の `vars` からは見えるため）。`task dev` は `-X` を付けないため、アプリの表示・更新確認には `main.go` の `version` の既定値（`internal/update` の `DevVersion`）が使われる。この既定値と、`build/config.yml` の `info.version`（Wails テンプレート由来。`task dev` が `-config` で読むファイルだが、`info.version` を使う手順はこのリポジトリにない）、`build/windows/wails.exe.manifest` の `assemblyIdentity` の版（exe に埋め込まれる。`VERSION` とは連動しない固定値）、`frontend/package.json` の `version`（`private` で、フロントのコードや生成物から参照しない。配布物の版とは連動しない）は `0.0.0` に揃えてあり、`VERSION` の既定値を変えるときは `Taskfile.yml`・`main.go`（`DevVersion`）・`config.yml`・manifest・`frontend/package.json` も一緒に変える。`0.0.0` は dev・ローカルビルド専用の版で、更新確認をしない（通信せず、「新しい版あり」にもしない）。nightly も正式版でないので、ousiass-license の更新 API を呼ばない（NF-D03）。正式版（`VERSION=X.Y.Z`。CI の `0.99.x` を含む）だけが、ousiass-license に更新を確認する |
| WebView2 | 無い PC ではインストーラーに同梱したブートストラッパー（Microsoft 配布。ビルド時に `wails3 generate webview2bootstrapper` で取得）で入れる |
| 対応 | Windows 10 以降の x64、と ARM64 の Windows 11（build 22000 以降）。ARM64 には専用のビルドを作らず、**x64 版の exe とインストーラーを x64 エミュレーションで動かす**（#13。下の「ARM64 の扱い」）。それ以外（ARM64 の Windows 10・32 bit 版など）はインストーラーが中止する（サイレントはエラーコード 64） |

#### ARM64 の扱い（#13）

**決定**: (a) x64 のインストーラーを ARM64 の Windows 11 でも許可する。ARM64 専用のビルド・インストーラーは作らない。

- 根拠: ARM64 の Windows 11 の実機（GitHub Actions の `windows-11-arm`、Windows 11 Enterprise 10.0.26200）で、CI が作った x64 版の `nefos-inbox.exe` を起動し、15 秒後も動いていて「Nefos Inbox」のウィンドウがあり、WebView2（`msedgewebview2`）が動き、`%APPDATA%\Nefos Inbox` に DB とログができることを確認した。インストーラーは、ARM64 では `${IsNativeAMD64}` が偽になるため、変更前は終了コード 64 で中止した（同じ実機で確認）。
- インストーラーの条件（`.onInit`）: x64 は Windows 10 以降、ARM64 は Windows 11（`${AtLeastBuild} 22000`）以降。ARM64 の Windows 10 は x64 エミュレーションを持たない（x86 のみ）ため対象外。
- CI: `ci.yml` の `installer-arm64`（`windows-11-arm`）が、`build` ジョブで作った x64 の成果物（旧版・新版のインストーラーと exe）を受け取り、`test-installer.ps1`（下の「検証」と同じ）と、exe が 15 秒動き続けて「Nefos Inbox」のウィンドウが出る確認を ARM64 の実機で通す。
- 範囲外: 通常の操作（Gmail 同期・返信・設定）をエミュレーション下で通した確認はしていない（起動までの確認）。性能はネイティブより下がりうる。ARM64 のネイティブ版が必要になったら、`build/windows/Taskfile.yml` の `ARCH`（`generate:syso` は `arm64` に対応済み）・インストーラー名の `amd64`・`release.yml` を足す別の作業になる。

#### 第三者ライセンスの表記（`NOTICE`）

Nefos Inbox 本体は AGPL-3.0（`LICENSE`）。同梱する依存のライセンス表記と、MPL-2.0 の依存のソース入手先を、リポジトリ直下の `NOTICE` にまとめる（#3）。

- 作り方: `bun .github/scripts/gen-notice.ts`（`NOTICE` を書き換える。`--check` は最新でなければ失敗するだけで書き換えない）。Go はリリースと同じ `GOOS=windows GOARCH=amd64 -tags production` の `go list -deps` で実際に exe へリンクされるモジュールと標準ライブラリ、フロントは `frontend/package.json` の `dependencies` から `bun.lock` をたどった本番用の依存（`devDependencies` は含めない）を対象にする。各パッケージの LICENSE／COPYING／NOTICE を集め、同一の全文はまとめて 1 回だけ載せる。前提は `go mod download` 済みのモジュールキャッシュと `bun install --frozen-lockfile` 済みの `frontend/node_modules`
- MPL-2.0 の依存（現在は `github.com/hashicorp/golang-lru/v2` と、MPL-2.0 OR Apache-2.0 の `dompurify`）は、冒頭の節に版・リポジトリ・その版のソース一式の入手先（Go は `proxy.golang.org` の zip、npm は `registry.npmjs.org` の tgz）を載せる。Nefos Inbox は MPL の依存のソースを改変しない
- ライセンスの種別を判定できない依存（`classify` の規則に無い全文）が増えるとスクリプトは失敗する。全文を確認して `.github/scripts/gen-notice.ts` に規則を足す
- 更新: `go.mod`・`frontend/package.json`・`bun.lock` を変えたら作り直してコミットする。CI の `lint` ジョブが `--check` で、`NOTICE` が古いまま通ることを防ぐ（生成は入力だけで決まる）。`NOTICE` は生成物のため `.linterly.yml` の `ignore` に入れている
- 配布: インストーラーが `NOTICE.txt` としてインストール先に置く（アンインストールで消す）。`release.yml` が同じ `NOTICE` を nightly の Release の成果物としても添付し、`SHA256SUMS.txt` に載せる

#### アンインストール時のデータの扱い

**利用者のデータは消さない**（#10 で決定。変える場合はここと README を直す）。理由: リフレッシュトークンなどの秘密は資格情報マネージャーにあり、消すと再認証が必要になる。誤って消す・更新のためにいったん消す、といった操作でデータを失わせない。完全に消したい利用者向けの手順は README に書く。

| 対象 | 場所 | アンインストールで |
|------|------|--------------------|
| プログラム本体・`uninstall.exe`・`NOTICE.txt`・スタートメニュー／デスクトップのショートカット・「アプリと機能」の登録 | インストール先、スタートメニュー、HKCU | 消す |
| インストール先フォルダ | `InstallLocation` | 空のときだけ消す（利用者が選んだフォルダの他のファイルを再帰削除しない） |
| 通知用の登録（Wails の通知サービスが起動時に書く） | `HKCU\Software\Classes\AppUserModelId\Nefos Inbox`、その `CustomActivator` の GUID の `HKCU\Software\Classes\CLSID\{GUID}`、`HKCU\Software\Nefos Inbox\NotificationCategories`（と空になった `HKCU\Software\Nefos Inbox`）。旧名（表示名を変える前の版）が書いた `HKCU\Software\Classes\AppUserModelId\Hitomado`、`HKCU\Software\Hitomado\NotificationCategories`（と空になった `HKCU\Software\Hitomado`）と旧名のショートカット（スタートメニューの `Hitomado.lnk`、あればデスクトップの `Hitomado.lnk`）も、アンインストールで新旧どちらの名前でも消す | 消す（次の起動で作り直される） |
| WebView2 のキャッシュ | `%APPDATA%\nefos-inbox.exe`（Wails の既定。アプリは Web ストレージを使わないため、利用者のデータは入らない） | 消す |
| DB・設定・ログ | `%APPDATA%\Nefos Inbox\` | **残す** |
| 資格情報（リフレッシュトークン・OAuth クライアントシークレット・AI の API キー） | Windows 資格情報マネージャー（ターゲット名 `Nefos Inbox:nefos-inbox/<種別>/<ID>`。v0.1.46 までは `Hitomado:hitomado/<種別>/<ID>`。アプリが読んだときに新しい名前へ移す） | **残す** |

#### 検証

`.github/scripts/test-installer.ps1`（CI の `build` ジョブ（windows-latest）と `installer-arm64` ジョブ（windows-11-arm））が、旧版（`0.99.1`）を入れる → 起動中（実行中の exe がある状態）の上書きが拒否され登録が変わらない → 新版（`0.99.2`）で上書きして `DisplayVersion`・exe の置き換え・exe のファイルバージョンと埋め込まれた `main.version`（exe 内の文字列。`-X` が効いていること）が新版になる → アンインストールでプログラム・ショートカット・登録が消え、`%APPDATA%\Nefos Inbox` のデータは残る、を確認する。これに先立ち、v0.1.46 までの形（`...\Programs\Hitomado\hitomado.exe`・旧名のショートカット・「アプリと機能」の旧い `InstallLocation`・`%APPDATA%\hitomado.exe`）の上に新版を上書きして、起動中の旧 exe を待つこと、新しい場所・exe・ショートカットへの張り替えと、旧いインストール先・旧名のショートカット・旧い exe が残らないこと、そこからのアンインストールを確認する。ローカルで実行するときは、実機のアプリと登録キー・`%APPDATA%\Nefos Inbox` を共有するため、既に Nefos Inbox（旧名 Hitomado）が入っている PC では `-Force` を付けない限り動かない（使い捨ての環境で `-Force` を付ける。スクリプトが消すのは自分が作ったマーカーだけ）。GUI のウィザード（コンポーネント選択・完了ページ）は自動検証していない。

CI では確かめられない項目（実アプリが起動中の上書き拒否、インストーラーの GUI ウィザード、「アプリと機能」の表示、資格情報マネージャー・トースト・トレイ・単一インスタンス、実 Gmail への通信など）は、[Windows 実機・実 Gmail での確認](windows-verification.md) に手順と確認結果を置く（#174）。

#### 4.3.1 データ・資格情報の引っ越し（#402）

アプリが起動時（`run.go` の `dataDir()`。Android のヘッドレス同期も同じ）に、`internal/datamigrate` で行う。インストーラーは触らない。

- 条件: 新しい保存先（Windows は `%APPDATA%\Nefos Inbox`、Android は `files/Nefos Inbox`）が**無く**、同じ親フォルダに旧い保存先（`Hitomado`）があるときだけ。新しい保存先が既にあれば何もしない（旧い保存先にも触れない）。
- 方法: まず旧い保存先の名前を新しい名前に変える（同じフォルダの中なので一瞬で、途中の状態がない）。名前を変えられないとき（ファイルが使用中など）は、隣の作業用フォルダ（`Nefos Inbox.migrating`）へ全部写し、写し終えてから新しい名前に変える。この場合、旧い保存先は残す。
- 失敗: どの段階で失敗しても旧い保存先は消さず、新しい保存先に半端な中身を残さず（作業用フォルダは片づける）、起動はエラーで止まる。原因が消えた次の起動でやり直す。
- 資格情報: 新しい名前（Windows はサービス名 `Nefos Inbox`、キー `nefos-inbox/<種別>/<ID>`）に無いとき、旧い名前（`Hitomado`、`hitomado/<種別>/<ID>`）を読み、新しい名前へ書き写して、読み戻して一致を確かめてから旧い項目を消す（`secrets.WithLegacy`）。書き写しに失敗したら旧い項目を消さず、読めた値をそのまま使い、次の読み出しでやり直す。Android は保存先（`hitomado_secrets`）と Keystore の鍵の別名は変えず、キー名の接頭辞だけを同じ保存先の中で移す。再ログインは要らない。
- 確認: `internal/datamigrate`（成功・新しい保存先が既にある・古い保存先が無い・名前変更の失敗〔写しに切り替わる〕・コピー失敗で古いデータが残る・やり直し）と `internal/secrets`（旧名の項目の移行・新しい値の優先・書き写し失敗で旧い値が残る・削除が両方に効く）の単体テスト。

#### 4.3.2 タスクバーのアイコンと AppUserModelID（#391）

上書き更新のあとに古い「W」のアイコンがタスクバーに残る件で、AppUserModelID（以下 AUMID）をプロセスとショートカットに付けるかを、2026-11-23 に一次資料（下の「出典」。取得日 2026-11-23）と Wails v3.1.0・go-toast v2.0.3 のソースで確かめ直した。**結論は「付けない」（#393 の判断を維持）。** 入れたのは、ウィンドウへの `ICON_BIG`・`ICON_SMALL` の設定（`internal/platform/windowicon_windows.go`）と、インストール・アンインストールの最後の `SHChangeNotify`（`build/windows/nsis/project.nsi`）。

**今の状態（ソースで確認）**

- Wails v3.1.0 は、プロセスに AUMID を設定しない（`SetCurrentProcessExplicitAppUserModelID` の呼び出しが `pkg/` に無い）。ウィンドウにもプロパティを付けない。通知サービスは `application.Options.Name`（`Nefos Inbox`）をそのまま AUMID にして、`HKCU\Software\Classes\AppUserModelId\Nefos Inbox` に `DisplayName`・`CustomActivator`・`IconUri` を書き、`CreateToastNotifierWithId("Nefos Inbox")` で送る（`pkg/services/notifications/notifications_windows.go`、`wintoast/registry.go`・`bind_windows.go`）。通知はレジストリ登録だけで動き、ショートカットは使わない。
- したがって今は「プロセスもショートカットも明示 AUMID なし」（下の表の (iii)）。タスクバーは、AUMID を exe やショートカットから自分で決める（Microsoft の言う「システムが付ける内部 AUMID」。アプリからは読めない）。
- インストーラー（NSIS）が作るスタートメニュー・デスクトップのショートカットにも AUMID は無い。

**組み合わせごとの扱い**

| | プロセス | ショートカット（スタートメニュー・デスクトップ・ピン留め） | Microsoft の資料での扱い |
|---|---|---|---|
| (i) | 明示 AUMID あり | 無い（今の版でピン留め・作成済みのもの） | 資料は「明示 AUMID を使うなら、実行中のウィンドウ・プロセス、ショートカット、ファイルの関連付けのすべてに同じ値を付ける」と要求する。(i) はこれを満たさない。ピン留めのボタンと実行中のウィンドウが別のボタンになる恐れが大きい［推測。資料は (i) の結果を明記していない。実機では未確認］ |
| (ii) | 明示 AUMID あり | 同じ値あり | 資料が定める形。同じボタンにまとまる。ショートカットの AUMID は「ショートカットを作るときに付ける」とされ、スタートメニュー・デスクトップなど複数あれば全部に同じ値を付ける |
| (iii) | 無い | 無い（今の状態） | 資料が許す形（AUMID は任意で、システムが推定する）。ただし「明示 AUMID だけが正確なふるまいを保証する」とも書かれている |

**付けない理由**

1. (ii) にするには、プロセス・スタートメニュー／デスクトップのショートカット・**既にユーザーがピン留めしているショートカット**の 3 つに同じ AUMID が要る。ピン留めは利用者の持ち物（`%APPDATA%\Microsoft\Internet Explorer\Quick Launch\User Pinned\TaskBar` の `.lnk` と、シェルが持つ並び順の情報）で、Microsoft は「プログラムからのピン留めは許されない」とする（Taskbar Extensions）。インストーラーが書き換えるのは公式な手段ではなく、並びや状態を壊す恐れがある。書き換えないと、更新した全員のピン留めが (i) になり、ボタンが 2 つに割れる。割れ方はピン留めしている人ほど重い。
2. 明示 AUMID は、プロセス側も「UI を出す前の起動処理」（Wails の起動前）で呼ぶ必要がある。Wails の `application.New` の前に呼ぶことになるが、Windows 実機で二重ボタンが出ないことを確かめられない（タスクバーのボタンの出方を CI で検査する手段が無い）。確かめられない変更を、全利用者の自動アップデートで配ることになる。
3. NSIS には、ショートカットへ `System.AppUserModel.ID` を付ける標準の機能が無い（IShellLink／IPropertyStore の COM 呼び出しを `System` プラグインで書くか、サードパーティのプラグインが要る。このリポジトリのビルド環境で使えるかは、Linux ホストでは確かめられなかった）。実機で試せない COM 呼び出しの手書きは、誤りに気づけない。
4. AUMID の形は、Microsoft では「128 文字以内・空白なし・`会社名.製品名`」。Wails が通知用に登録する名前は表示名と同じ `Nefos Inbox`（空白あり）で、`application.Options.Name` を変えないと変わらない。プロセスの AUMID を通知の AUMID とそろえるには、表示名（ウィンドウ・トレイ・About の表示にも使う）と別の値にできず、別の値にすると通知とタスクバーの AUMID が分かれる。表示名の変更は #399・#402 で登録の掃除まで要した重い作業だった。
5. 症状（ピン留めしていないタスクバーのボタンが古い「W」）の原因は、Explorer のアイコンのキャッシュと推測されている（悠太さんの PC の中は未確認）。実行時の `ICON_BIG`・`ICON_SMALL` とキャッシュ更新の通知は、この推測に沿う安全な手当てで、(iii) のまま効く。明示 AUMID が効くかどうかは、資料からは分からない。

同じ結論を、別のプロジェクトも出している（第三者の資料。一次資料ではない）: Elyra の RFC 0030 は、プロセスに明示 AUMID を付けると、AUMID の無いスタートメニューのショートカットからのピン留めが実行中のボタンと別になる、として付けない。

**通知の `IconUri` を、一時 PNG ではなくインストールした exe に向ける件（変更しない）**

- Wails の通知サービスは、`IconUri` を `%TEMP%\Nefos Inbox<GUID>.png` に固定している（`Options` に設定項目が無い）。通知を送るたびに、exe のアイコンリソース（ID 3）から書き直すので、PNG は常に今の exe のアイコン。古い「W」が通知に残る経路ではない。
- レジストリへの書き込み（go-toast の `writeStringValue`）は、同じ名前の値が既にあれば上書きしない。`IconUri` は、通知サービスの起動時（`Startup`）に最初に書いたパス（同じ名前の PNG）のまま変わらない。
- アプリが起動後にレジストリの `IconUri` を exe のパスへ書き換える案は、「`IconUri` が exe（`.exe,0` 形式）を受け付ける」ことを Microsoft の資料で確かめられなかった（資料にあるのは画像ファイル）。確かめられない書き換えは、通知の見た目を壊す恐れがあるので入れない。

**再検討の条件**: 次をすべて満たせるときに、プロセスとショートカットの AUMID を入れる。(1) Windows 実機で、旧版（AUMID なし）のピン留め・スタートメニューのショートカットがある状態から上書き更新して、ボタンが 1 つにまとまることを確かめられる。(2) 既存のピン留めへの対処（利用者に付け直しを案内する、など）を決める。(3) ショートカットへの AUMID の付け方（NSIS の `System` プラグインの COM 呼び出し、または検証済みのプラグイン）を実機の CI で確かめられる。確かめる手順は [windows-verification.md の H](windows-verification.md#h-タスクバーのアイコンと-appusermodelid391) に書いた。

**出典（取得日 2026-11-23）**

- [Application User Model IDs (AppUserModelIDs)](https://learn.microsoft.com/en-us/windows/win32/shell/appids)（AUMID が任意であること、明示するなら実行中のウィンドウ・プロセス・ショートカットのすべてに同じ値を付けること、ショートカットへは作成時に `System.AppUserModel.ID` を付けること、ID の形）
- [SetCurrentProcessExplicitAppUserModelID](https://learn.microsoft.com/en-us/windows/win32/api/shobjidl_core/nf-shobjidl_core-setcurrentprocessexplicitappusermodelid)（UI を出す前に呼ぶこと）
- [System.AppUserModel.ID](https://learn.microsoft.com/en-us/windows/win32/properties/props-system-appusermodel-id)（設定すると、タスクバーが該当のウィンドウ・ショートカットの情報を更新すること）
- [Taskbar Extensions](https://learn.microsoft.com/en-us/windows/win32/shell/taskbar-extensions)（グループは AUMID ごと。ピン留めはユーザーだけが行い、プログラムからのピン留めは許されない）
- [How to enable desktop toast notifications through an AppUserModelID](https://learn.microsoft.com/en-us/windows/win32/shell/enable-desktop-toast-with-appusermodelid)（インストーラーでショートカットへ AUMID を付ける方法。Windows 8 時代の資料で、Wails が使うレジストリ方式の `IconUri` には触れていない）
- [Elyra RFC 0030](https://elyracode.com/docs/framework/0030-windows-app-identity)（第三者。同じ判断の例）

### 4.4 macOS の `.app`

macOS（Apple シリコン = arm64）の配布物。リリースでは Developer ID Application で署名し、Apple の公証を通して staple した `.app` を zip にする（NF-D06・NF-D07）。`build/darwin/`（`Taskfile.yml`・`Info.plist`・`icons.icns`・`sign.sh`・`notarize.sh`）は Wails v3.1.0 の `wails3 init`／`wails3 update build-assets` のテンプレートを、`build/windows`・`build/android` と同じ流儀（版は `VERSION=X.Y.Z`〔nightly は `X.Y.Z-nightly.YYYYMMDD[.N]`〕で渡し、既定値 `0.0.0` はルートの `Taskfile.yml` の `includes`（`darwin`）の `vars`〔`APP_VERSION`・`NUM_VERSION`〕に 1 か所だけ書く）に直したもの。

| 項目 | 内容 |
|------|------|
| ファイル名 | nightly の成果物 `nefos-inbox-<タグ>-macos-arm64.zip`（`bin/` の `nefos-inbox-vX.Y.Z-macos-arm64.zip`）と、正式版の更新ファイル `nefos-inbox-<X.Y.Z>-darwin-arm64.zip`（R2 のキーは `nefos-inbox/<X.Y.Z>/darwin-arm64/…`）。どちらも中身は同じ作りで、`Nefos Inbox.app` 1 つ（`ditto -c -k --keepParent`。署名・公証のチケットと属性を保つ）。Intel（amd64）は nightly でも正式版でも作らない（PR の CI の `macos` ジョブだけ、クロスビルドの確認として amd64 も作る）。zip の形式（dmg にしない）は仮決め（NF-D07） |
| ビルド | macOS 上で `task package VERSION=… [ARCH=arm64]`（`darwin:package`）。`go build -tags production -trimpath`、cgo 有効（WebKit・Cocoa）、`-X main.version=<VERSION そのまま>`、`MACOSX_DEPLOYMENT_TARGET=12.0`（`Info.plist` の `LSMinimumSystemVersion` と同じ）。Linux・Windows からのクロスビルドは行わない |
| `.app` | `Contents/MacOS/nefos-inbox`・`Contents/Info.plist`・`Contents/Resources/icons.icns`。`CFBundleVersion`・`CFBundleShortVersionString` は `PlistBuddy` で数値の `X.Y.Z`（`NUM_VERSION`。nightly でも `X.Y.Z` だけ）に書き換える。バンドル ID は `jp.ousias.hitomado` |
| 署名（リリース） | 環境変数 `MACOS_SIGN_IDENTITY`（`macos-keychain.sh setup` が、一時キーチェーンの Developer ID Application の証明書のハッシュを `GITHUB_ENV` に書く）があるとき、`sign.sh` が入れ子のコードを深いものから順に、最後に `.app` を `codesign --options runtime --timestamp`（hardened runtime）で署名する（`--deep` は使わない）。`MACOS_KEYCHAIN` があれば、そのキーチェーンだけから証明書を探す |
| 公証・staple（リリース） | `notarize.sh` が `.app` を `ditto` で固めた一時の zip を `xcrun notarytool submit --wait --timeout 30m` で公証に出し（App Store Connect の API キー `APPLE_API_KEY_PATH`・`APPLE_API_KEY_ID`・`APPLE_API_ISSUER_ID`）、status が `Accepted` でなければ `notarytool log` を出して失敗する。通ったら `xcrun stapler staple` を `.app` に貼り（直後はチケットが取れないことがあるので 15 秒おきに 5 回まで）、`stapler validate`・`spctl --assess` で検証する。そのあとに `.app` を zip にする（staple 済みの .app が入る）。`MACOS_SIGN_IDENTITY` が無いときは何もしない |
| 署名（ローカル・PR の CI） | `MACOS_SIGN_IDENTITY` が無いときは ad-hoc（`codesign --force --deep --sign -`）だけで、公証はしない（arm64 のバイナリは署名が無いと起動しないため）。ローカルのビルドや PR の CI の zip は、ダウンロードして開くと Gatekeeper の警告が出る |
| 検査 | `.github/actions/build-macos` が、`plutil -lint`、`Info.plist` の版・バンドル ID、`lipo -archs`（`arm64`／`x86_64`）、実行ファイルに版が埋め込まれていること、zip を展開し直した `.app` の `codesign --verify --deep --strict` を確認する。署名と公証があるとき（`MACOS_SIGN_IDENTITY` あり）は、さらに `Authority=Developer ID Application`・hardened runtime（`runtime` フラグ）・`stapler validate`・`spctl --assess --type execute` を確認する（ad-hoc のときは `Signature=adhoc`）。`arm64` は起動して 10 秒生きていることも確認する |
| 秘密の扱い | 証明書（.p12）・パスワード・API キー（.p8）は Environment `release` の Secret・Variable（§4.2.1）。`macos-keychain.sh setup` が、使い捨てのパスワードの**一時キーチェーン**（`$RUNNER_TEMP`）に証明書を入れ、Apple の公式 URL（`https://www.apple.com/certificateauthority/DeveloperIDCA.cer`・`DeveloperIDG2CA.cer`）から取った Developer ID の中間証明書（sha256 をログに出す。取れなければ止まる）も入れ、一時キーチェーンを検索リスト（user ドメイン）の末尾に足してから署名用の証明書を探す（鎖が組めないと `find-identity -v` が有効と判定しないため。検索リストは元の内容を控え、`teardown`・失敗時に必ず戻す。既定のキーチェーンは変えない）。見つからないときは、`-v` なしの `find-identity` の一覧と、一時キーチェーンの証明書の名前・Team ID・発行者だけをログに出して失敗する（証明書・鍵の中身は出さない）。.p8 は一時ファイルに書く。`GITHUB_ENV` に出るのはキーチェーンのパス・証明書のハッシュ・.p8 のパスだけ。`macos-keychain.sh teardown` を `if: always()` で必ず呼び、キーチェーンと一時ファイルを消す。コマンドライン・ログ・artifact に秘密を出さない |
| 更新 | 正式版は、アプリが ousiass-license から zip を取って（Ed25519 署名で検証。NF-S17）、展開 → `codesign --verify --deep --strict` → `.app` を差し替え → `open -n` で入れ替える（NF-D03）。nightly は更新の対象外（手で入れる）。データは `~/Library/Application Support/Nefos Inbox/`、資格情報はキーチェーン |
| アイコン | `build/darwin/icons.icns`（PNG 圧縮の ICNS。16〜1024px、@2x を含む）と、作り直し用の `build/darwin/icons.iconset/`（同じ PNG。macOS では `iconutil -c icns` で作り直せる）は、ロゴ v5c の素材（#379）をそのままコミットしている。`build/appicon.png`（1024px。Wails の `wails3 generate icons` の入力）・`build/windows/icon.ico` も同じ素材で、`wails3 generate icons` で作り直すと素材（プリズム入りの 1024px と、小さいサイズごとに整えた絵）と変わるので、ロゴが変わるとき以外は作り直さない |

## 5. Lint

### 5.1 Go（golangci-lint）

- 設定: `.golangci.yml`（golangci-lint v2 形式）
- 有効にするリンター（目安）: `errcheck`、`govet`、`staticcheck`、`unused`、`ineffassign`、`errorlint`、`bodyclose`、`gosec`
- 自動生成コード（sqlc、バインディング）は生成ヘッダーにより既定で除外される
- 機密のログ出力禁止（[NF-S10](../requirements/non-functional.md#1-セキュリティ)）は lint では強制できないため、コードレビューとテストで担保する

### 5.2 フロントエンド（Biome）

- 設定: `biome.json`。対象は `files.includes` の `frontend/src/**`・`frontend/test/**`・`frontend/*.ts`・`frontend/package.json`・`frontend/tsconfig.json`・`biome.json`。次の 2 つは除外する（`files.includes` の `!` で指定）
  - `frontend/bindings`: 生成物（`wails3 generate bindings` の出力）
  - `frontend/src/assets/provider-logos`: ベンダー提供のロゴ素材（`NOTICE` と公式ロゴの SVG。ソースコードでも生成物でもなく、Biome の整形で書き換えない。[コンポーネント設計](../components/overview.md) の `ProviderIcon`）
- 型検査は Biome の範囲外のため、`vue-tsc --noEmit` を CI／pre-push で実行して補う
- **確認結果**: Biome 2.6.4 は `html.experimentalFullSupportEnabled` で `.vue` の `<script>` と `<template>` を lint する（未使用変数・`==`・`<img>` の alt 欠落を検出できることを確認した）。ESLint の追加は行わない。設定はルートの `biome.json`

### 5.3 フロントエンドのテスト（`bun test`）

- ランナーは **`bun test`**。パッケージ管理・Taskfile・CI・Hooks をすべて bun に統一する
- テストファイルは `frontend/src/**/*.test.ts` と `frontend/test/*.test.ts`（共有のセットアップ `setup.ts` もここ）。DOM が必要なテストは `@happy-dom/global-registrator` を `frontend/bunfig.toml` の `[test] preload` で登録する
- **実装時に最初に検証する項目**（検証結果: 1・2 とも **bun 1.3.14 で成立**。`frontend/bunfig.toml` の preload（`test/setup.ts`）で happy-dom の登録と `.vue` ローダーを行い、Vue Test Utils で SFC をマウントできる。代替案は不要）:
  1. `bunfig.toml` の `[test] preload` に、`@happy-dom/global-registrator`（DOM の登録）と、`Bun.plugin` で `@vue/compiler-sfc` を使って `.vue` をコンパイルするローダーを登録し、`bun test` で SFC を import できるか
  2. Vue Test Utils が bun＋happy-dom 上で動くか
- **成立しない場合の代替**:
  1. コンポーネントのテストは薄く保ち、判断を伴うロジック（`lib/sanitize`、`lib/signature`、`lib/format`、ストア）を `.ts` に切り出して `bun test` でテストする
  2. SFC のテストが必要なら、純 TS ロジックのみ `bun test`、SFC のみ Vitest という併用に切り替える（そのときはランナーが 2 つになるため、CI・Hooks・本書を直す）

## 6. Format

| 対象 | ツール | 設定 |
|------|--------|------|
| Go | `golangci-lint fmt`（gofmt＋goimports） | `.golangci.yml` の `formatters` |
| TypeScript／Vue／JSON／CSS | Biome format | `biome.json` |
| 共通 | EditorConfig | `.editorconfig`（UTF-8、LF、末尾改行） |

- Windows の改行は `.gitattributes` で LF に統一する（`* text=auto eol=lf`）

## 7. Linterly

行数の上限でファイル・ディレクトリの肥大化を防ぐ。

```yaml
# .linterly.yml
rules:
  # max_lines_per_file / max_lines_per_directory はデフォルト値（300/2000）を使う。
  # 特別な理由がない限り変更しない。
  # max_lines_per_file: 300
  # max_lines_per_directory: 2000
  warning_threshold: 10

count_mode: all
default_excludes: true
language: ja

# 生成コードなど明確な理由がある場合のみ追加する。
ignore:
  # ソースコードではないもの（仕様書・ライセンス全文・ロックファイル）。
  - "docs/**"
  - "LICENSE"
  - "NOTICE"
  - "frontend/bun.lock"
  # 生成物（Wails のバインディング・sqlc の出力）。
  - "frontend/bindings/**"
  - "internal/store/db/**"
  # Wails が出力する Android プロジェクト一式（Java・Gradle）。
  - "build/android/**"
```

- `.linterlyignore` は作らない（Linterly は `.linterlyignore` と `.linterly.yml` の `ignore` が両方あると後者を無視するため、除外は `.linterly.yml` の `ignore` に一本化する）。手書きソースコードの除外パターンは追加しない。除外は、ソースコードでないもの（`docs/**`・`LICENSE`・`NOTICE`・`frontend/bun.lock`）、生成物（`frontend/bindings/**`・`internal/store/db/**`）、Wails が出力する Android プロジェクト一式（`build/android/**`。Java・Gradle。[Android ビルド](android.md)）に限る
- 生成物（`sqlc` の出力、Wails のバインディング）は、手書きでなく明確な理由があるため、上の `ignore` で除外している
- `count_mode: all` は変更しない
- 実行: `bunx linterly check`（pre-commit ではステージ済みファイル、CI では全体）

## 8. Git Hooks

Lefthook を使う。`lefthook install` で有効化する。`--no-verify` は使わない（リポジトリ規約）。

```yaml
# lefthook.yml
pre-commit:
  parallel: true
  commands:
    go-lint:
      glob: "*.go"
      run: golangci-lint run
    biome:
      glob: "*.{ts,vue,json,css}"
      run: frontend/node_modules/.bin/biome check --staged --no-errors-on-unmatched
    linterly:
      run: frontend/node_modules/.bin/linterly check {staged_files}

pre-push:
  commands:
    go-test:
      run: go test ./...
    bun-test:
      root: "frontend/"
      run: bun test
    typecheck:
      root: "frontend/"
      run: bun run typecheck
```

- pre-commit: lint＋format 検査＋Linterly（ステージ済みファイル対象）。Go の lint はパッケージ単位の解析が必要なため `golangci-lint run` を全体に対して実行する
- pre-push: `go test ./...`、`bun test`、`vue-tsc --noEmit`（`bun run typecheck`）を、変更の有無にかかわらず実行する。ビルド（Windows）は CI に任せる
- 生成物の差分検査は CI で行う（ローカルでは `task check`）

## 9. Swagger/OpenAPI

対象外。Nefos Inbox は HTTP サーバーを持たず、フロントと Go の境界は Wails のバインディングである。契約は [バインディング仕様](../api/endpoints.md) に記載し、TypeScript クライアントは `wails3 generate bindings` で生成する（生成物の差分検査は §4.1 の `lint` ジョブ）。`SWAGGER_ENABLED` や Stoplight Elements の組み込みは行わない。

## 改訂履歴

| 版 | 日付 | 変更内容 | 変更理由 |
|----|------|---------|---------|
| 1.0 | 2026-11-02 | 新規作成 | 初版 |
| 1.1 | 2026-11-02 | フロントのテストランナーを Vitest から `bun test` に変更（§3.3、§4.1、§8、§5.3 を新設） | bun への統一方針 |
| 1.2 | 2026-11-02 | §5.3 に preload・SFC ローダーの検証項目と Vitest 併用の代替を明記。§8 の pre-push に `vue-tsc` を追加 | `bun test` の前提（DOM・.vue）が未検証であること、template の型エラーを検出するため |
| 1.3 | 2026-11-02 | §5.2・§5.3 の検証結果、ubuntu での purego 実行を反映。Linterly の除外を `.linterly.yml` の `ignore` に一本化（`.linterlyignore` は削除） | 実装（#1）での検証 |
| 1.4 | 2026-11-02 | §4.1 の `ci.yml` から `main` への push トリガーを外し、§4.2 の `release.yml` を「`main` への push で patch を自動で上げて公開」に変更。タグ決定スクリプトとそのテストを追加 | 自動リリース（#8） |
| 1.5 | 2026-11-02 | §4.3（Windows インストーラー: NSIS・利用者ごと・上書き更新・アンインストール時にデータを残す方針）を追加。§4.1 の `build` と §4.2 の成果物を zip からインストーラーに変更。`task package`・版番号の一元化（`VERSION`） | #10 |
| 1.6 | 2026-11-03 | §4.3 の版番号に、`VERSION` を渡さないときの版（`0.0.0`）と、`main.go`・`build/config.yml`・`wails.exe.manifest` の既定値を揃える方針を追記 | #12 |
| 1.7 | 2026-11-03 | 冒頭の「設定ファイルはまだ存在しない」を削除し、§7 の YAML 例を実際の `.linterly.yml`（有効な `ignore`）に揃えた。§3.3 に `build:dev`、§4.1 のセットアップのキャッシュ（Go のみ既定、フロントは明示なし）、§5.2 の Biome の対象範囲、§5.3 のテスト配置（`frontend/test/`）を実装に合わせた | #27、#28 |
| 1.8 | 2026-11-03 | §4.3 に第三者ライセンスの表記（`NOTICE`）の作り方と配布（インストーラー同梱・Release 添付）、§4.1 の `lint` に最新性検査、§4.2 の成果物に `NOTICE` を追記。§7 の除外に `NOTICE` を追加 | #3 |
| 1.9 | 2026-11-03 | §4.3 の版番号に、`VERSION` の既定値の定義を `Taskfile.yml` の `includes` の `vars` 1 か所にまとめたこと、`frontend/package.json` の `version` を `0.0.0` に揃えたこと、版が `0.0.0`（dev・ローカルビルド）のときは更新確認をしないことを反映 | #19、#20、#21 |
| 1.10 | 2026-11-03 | Android ビルド基盤を [android.md](android.md) に分けて追加し、§3.3 に導線を足した。CI（`ci.yml`）に `Go lint (android)` と `android` ジョブを追加（§4.1） | #82 |
| 1.11 | 2026-11-04 | §4.1 に Android の E2E（`android-e2e.yml`。手動実行のみ）の補足を追記 | #90 |
| 1.12 | 2026-11-04 | §4.1 の `lint` の行で重複していた android タグ側の lint の記述を 1 つにし、§7 の `.linterly.yml` の例と除外の説明に `build/android/**` を追加 | 実際の `.linterly.yml` との整合（統合の研磨） |
| 1.13 | 2026-11-04 | §4.3 の上書き更新に、自動アップデートが使うインストーラーの引数（`/S`・`/WAIT=秒`・`/RELAUNCH`）と、CI の `test-installer.ps1` に `/WAIT` の確認を追加した旨を追記 | #103 |
| 1.14 | 2026-11-05 | Android の APK（§4.2 と android.md §8）・macOS の zip（§4.4 を新設）を Release に添付し、`SHA256SUMS.txt` に載せる。`ci.yml` に `macos` ジョブ、composite action（`setup-android`・`build-android-apk`・`build-macos`）を追加。ツール表・タスク表を更新 | Android・macOS の試験版の配布（NF-D06） |
| 1.15 | 2026-11-06 | §4.3 の検証に、実機でしか確かめられない項目の手順と結果の記録先として [windows-verification.md](windows-verification.md) への導線を追加 | #174 |
| 1.16 | 2026-11-06 | §4.3 の対応を「x64 と ARM64 の Windows 11（x64 エミュレーション）」に変更し、「ARM64 の扱い」を追加。§4.1 に `installer-arm64`（windows-11-arm）を追加 | #13 |
| 1.17 | 2026-11-10 | Android の APK の署名を、使い捨ての鍵から Secrets の固定鍵に変更（§4.1 の `android` ジョブの説明、§4.2 の Release の説明。公開時に固定鍵が無ければ失敗する。PR の CI は使い捨ての鍵のまま）。署名鍵の選択スクリプトの単体テストを `test` ジョブに追加 | #310 |
| 1.18 | 2026-11-13 | `go.mod` の `go` 行を修正済みのパッチ版（1.26.11）に上げ、§4.1 に `vulncheck` ジョブ（`govulncheck`）と `test` ジョブの `-race` ステップ（ubuntu）を追加 | #328、#331 |
| 1.19 | 2026-11-14 | §2 のディレクトリ構造に `.github/actions/setup-android`・`build-android-apk`・`build-macos`、`.github/scripts` の `gen-notice.ts`・`prepare-android-signing.sh`、`android-e2e.yml`、`build/darwin/`・`build/android/` を追記。§4.1 の `test` の行に、ubuntu で走るスクリプトテスト 3 本（`next-version_test.sh`・`check-elf-align_test.sh`・`prepare-android-signing_test.sh`）を追記 | #361 |
| 1.20 | 2026-11-14 | §4.4 のアイコンの行を、`wails3 generate icons` で作る方式から、ロゴ v5c の素材（`appicon.png`・`icon.ico`・`icons.icns`・`icons.iconset/`）をコミットする方式に変更 | #379 |
| 1.21 | 2026-11-18 | 製品の表示名を Hitomado から Nefos Inbox に変更（#399）。リポジトリ名・ファイル名・データの保存先・資格情報の名前は変えない | #399 |
| 1.22 | 2026-11-19 | 内部の名前を `nefos-inbox`、フォルダ名を `Nefos Inbox` にそろえた（#402）。§4.3 に、exe・インストール先・旧名の掃除と、配布ファイル名の互換（旧名の添付も付ける）を追記し、§4.3.1 に、データ・資格情報の引っ越しを追加。リポジトリの GitHub 上のリネームは別に行う | #402 |
| 1.23 | 2026-11-23 | §4.3.2 を追加。#391 の AppUserModelID を付けない判断を、Microsoft の資料と Wails v3.1.0・go-toast のソースで確かめ直して記録（組み合わせごとの扱い・付けない理由・通知の `IconUri` を変えない理由・再検討の条件・出典）。§4.3 の表から参照し、実機の確認手順を windows-verification.md の H に追加 | #391 |
| 1.24 | 2026-11-28 | §4.2 の Release 成果物名を `nefos-inbox-<タグ>-…` に直し、Windows インストーラーの旧名コピー（`Legacy installer name`）を追記。§4.1 の `test` の行に Android ランチャーアイコンの検査を追記 | #460、#462、#467 |
| 1.25 | 2026-11-28 | §4.1 の `lint` に e2e タグ側の Go lint、`test` に e2e タグの Go コードの `go vet`・`go test`（ubuntu）を追記。PR の CI で E2E モードのビルドが壊れたことに気づけるようにした | #465 |
| 1.26 | 2026-11-28 | §4.1 の `lint` に windows タグ側の Go lint（`Go lint (windows)`）を追記。`//go:build windows` のファイルも `golangci-lint` の対象にした | #466 |
| 1.27 | 2026-11-28 | §5.2 の Biome の除外に、`frontend/src/assets/provider-logos`（ベンダー提供のロゴ素材）を追記。`biome.json` の `files.includes` に合わせた | #471 |
| 1.28 | 2026-11-28 | §4.3 のアンインストール表の「通知用の登録」で、今の版が書く `NotificationCategories` のキーを `HKCU\Software\Nefos Inbox` に直し、旧名の `Hitomado` 側は「新旧どちらの名前でも消す」並びに移した。`project.nsi` の Uninstall に合わせた | #476 |
| 1.29 | 2026-12-13 | リリース CI を ousiass-license 連携に合わせて書き直した（§4.2）。`main` への push は nightly（GitHub Releases の prerelease。Windows・Android・macOS arm64）だけ、正式版は `vX.Y.Z` のタグの push か Run workflow だけで、Windows・macOS arm64 の更新ファイルを署名 → R2 → ousiass-license に登録（staging → production）し、GitHub Release は作らない。§4.2.1 に Secrets・Variables・Environments の名前一覧と値が無いときの振る舞い（スキップせず失敗）、§4.2.2 に悠太さんの作業（鍵・R2・ousiass-license・Apple・Environment の Deployment branches を `main` と `v*` タグだけに制限する推奨）を追加。失敗した版は新しい版番号で出し直す。§4.4 を macOS の署名（Developer ID）・公証・staple に書き換え（試験版でなくなった。amd64 は配らない）。§4.3 の旧名 `hitomado-*-setup.exe` の添付を廃止、版番号に nightly と数値の版（`NUM_VERSION`）を追加。§4.1・§2・§3 を新しいスクリプト・workflow に合わせた | #558・#562 |
| 1.30 | 2026-12-13 | `go.mod` の `go` 行を 1.26.12 に、`golang.org/x/net`・`go-jose` を修正済みの版に上げた（`vulncheck` が標準ライブラリ・x/net・go-jose の新しい脆弱性で落ちたため） | #558 |
