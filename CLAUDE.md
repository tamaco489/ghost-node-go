# ghost-node-go

負荷テストの標的にする HTTP サーバー。Go で作る。
振る舞いが分かっている対象にして、負荷テストツールが正しく測れているかを確かめる物差しにする。

個人の検証用で、本番では運用しない。本物の認証、外部サービスとの連携、TLS、リアルタイム通信 (WebSocket、UDP) は作らない。

今あるエンドポイントは `GET /v1/health` だけ。

## 前提

| 項目       | 内容                                                                                                                               |
| ---------- | ---------------------------------------------------------------------------------------------------------------------------------- |
| 言語       | Go (バージョンは `go.mod` と `.tool-versions`)                                                                                     |
| 構成       | クリーンアーキテクチャ。依存の向きは golangci-lint の `depguard`                                                                   |
| 通信       | HTTP/1.1 の REST と JSON。標準の `net/http`                                                                                        |
| テスト     | 標準の `testing`                                                                                                                   |
| API の定義 | OpenAPI 3.1.2 を手で書き、Swagger UI (コンテナ) で表示する                                                                         |
| ポート     | サーバー 28080、管理用 29090 (既定では `127.0.0.1` だけで開く)、Swagger UI 28081、手元の PostgreSQL 25432 (`127.0.0.1` だけで開く) |
| コマンド   | `just` のレシピにまとめる                                                                                                          |
| CI         | GitHub Actions                                                                                                                     |
| DB         | PostgreSQL と pgx、SQL は手で書く                                                                                                  |

**この表にない技術は、まだ決まっていない。** 勝手に選ばず、ユーザーに確かめる。

## 規約とドキュメントの場所

規約は `.claude/rules/` にある。**このファイルには規約を再掲しない。** 規約を足したらこの表にも足す。

- 「常に」の規約は、毎回読み込まれる
- それ以外は `paths` に合うファイルを Read で開いたときに読み込まれる。新しいファイルを作る前や、シェルで編集する前は、対象の規約を Read で開く

| ファイル                                        | 内容                         | 読み込まれるとき         |
| ----------------------------------------------- | ---------------------------- | ------------------------ |
| `.claude/rules/common/working.md`               | 作業の範囲、承認、検証、報告 | 常に                     |
| `.claude/rules/common/subagents.md`             | エージェントの使い分け       | 常に                     |
| `.claude/rules/common/writing.md`               | 日本語の書き方と書式         | 常に                     |
| `.claude/rules/code/comments.md`                | コメントの書き方             | 常に                     |
| `.claude/rules/code/justfile.md`                | justfile とシェルの書き方    | 常に                     |
| `.claude/rules/github/labels.md`                | ラベルの一覧                 | 常に                     |
| `.claude/rules/go/common.md`                    | Go の共通の書き方            | Go のコードと設定        |
| `.claude/rules/go/architecture.md`              | 層と依存の向き               | `cmd/`、`internal/`      |
| `.claude/rules/go/http.md`                      | HTTP サーバー                | `handler`、起動の処理    |
| `.claude/rules/go/test.md`                      | テスト                       | `*_test.go`              |
| `.claude/rules/go/sqlgen.md`                    | SQL を生成するツール         | SQL の生成ツールと CSV   |
| `.claude/rules/docs/writing.md`                 | 文書の書き方                 | `docs/`、README          |
| `.claude/rules/db/schema.md`                    | テーブルの定義               | `db/schema/`             |
| `.claude/rules/db/load.md`                      | データの投入                 | `db/`                    |
| `.claude/rules/container/docker.md`             | コンテナ                     | Dockerfile、Compose      |
| `.claude/rules/github-actions/common.md`        | 権限、action の固定          | workflow と action       |
| `.claude/rules/github-actions/ci.md`            | CI                           | `ci-*.yaml`              |
| `.claude/rules/github-actions/cd.md`            | CD                           | `cd-*.yaml`              |
| `.claude/rules/github-actions/claude-action.md` | Claude を動かす workflow     | `claude-*.yaml`          |
| `.claude/rules/deps/update.md`                  | 依存の更新                   | バージョンを書くファイル |
| `.claude/rules/claude/general.md`               | `CLAUDE.md`、権限、フック    | 設定とフック             |
| `.claude/rules/claude/rules.md`                 | 規約の書き方                 | `.claude/rules/`         |
| `.claude/rules/claude/agents.md`                | エージェントの書き方         | `.claude/agents/`        |
| `.claude/rules/claude/skills.md`                | スキルの書き方               | `.claude/skills/`        |
| `.claude/rules/claude/retrospective.md`         | スキルの振り返り             | `.claude/skills/`        |

`docs/` は規約ではなく現状の説明を持つ。**構成や前提を変えたら一緒に更新する。** 英語 (`.md`) と日本語 (`.ja.md`) の両方をそろえる。API の定義 (`.openapi.yaml`) は日本語の 1 つだけで、英語版は作らない。

| ドキュメント                                               | 内容                                     | 更新する条件                                           |
| ---------------------------------------------------------- | ---------------------------------------- | ------------------------------------------------------ |
| [docs/README.ja.md](docs/README.ja.md)                     | リポジトリの説明、目的、対象外、使う技術 | 前提の表を変えたとき、文書を追加・移動したとき         |
| [docs/usage/running.ja.md](docs/usage/running.ja.md)       | 起動と停止、環境変数、検査、層の依存     | 起動の手順、環境変数、期限、レシピ、層を変えたとき     |
| [docs/api/load.ja.md](docs/api/load.ja.md)                 | API の振る舞い、呼び出しの例             | API を足すか変えたとき                                 |
| [docs/api/load.openapi.yaml](docs/api/load.openapi.yaml)   | API の定義 (OpenAPI)                     | パス、項目、範囲、ステータスコード、エラーを変えたとき |
| [docs/api/admin.ja.md](docs/api/admin.ja.md)               | 管理用の API の振る舞い、呼び出しの例    | 管理用の API を足すか変えたとき                        |
| [docs/api/admin.openapi.yaml](docs/api/admin.openapi.yaml) | 管理用の API の定義 (OpenAPI)            | パス、項目、ステータスコード、エラーを変えたとき       |

README とこのファイルでは、負荷テストの標的にする HTTP サーバーとだけ説明し、題材には触れない。

## 禁止事項

- `main` へ直接コミット・push しない
- コミットと push は、毎回ユーザーの承認を得てから行う。ファイルの修正の承認を、コミットの承認とみなさない
- `rm -rf` を使わない。ファイルの削除は `rm -f` を使う
- フックや署名を飛ばさない (`--no-verify`、`--no-gpg-sign`)
- 機密情報を、コード、ログ、ドキュメントに書かない。`.env` をコミットしない
- リポジトリは公開されている。個人の情報を、コード、Issue、PR に書かない

## GitHub の運用 (gh-flow)

コミット・Issue・PR は gh-flow プラグインの規約に従う。規約は gh-flow のスキルが実行時に読み込む。

| 作業                      | スキル                           |
| ------------------------- | -------------------------------- |
| コミットから PR まで      | `/gh-flow:smart-commit`          |
| メイン Issue とサブ Issue | `/gh-flow:create-release-issues` |
| リリース PR               | `/gh-flow:create-release-pr`     |
| ラベルの GitHub への反映  | `/gh-flow:sync-labels`           |

- 規約に合わない操作は gh-flow の hooks が拒否する
- ラベルの一覧は `.claude/rules/github/labels.md` に置く
- リリースブランチを使うかは `.claude/gh-flow.json` の `release_branch` で決める。`false` ならリリース PR は使わない
- PR のブランチに push したら、毎回バックグラウンドのエージェントに CI を監視させる。サブエージェントが作業用のコピー (`.claude/worktrees/`) で PR を作ったら、報告を受けたあとに片付ける (gh-flow の `rules/after-push.md`)
- 直下に新しい領域 (ディレクトリ、CI、CD) を追加したら `/gh-flow:setup` を実行する
