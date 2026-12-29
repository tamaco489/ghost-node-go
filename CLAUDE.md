# ghost-node-go

負荷テストの標的にする HTTP サーバー。Go で作る。`ghost-node` (C++) の API を Go で実装し直す検証用で、本番では運用しない。

今の目標は、サーバーをローカルで起動し、`curl` で healthcheck が通ることと、その API の定義を Swagger UI で表示すること。ほかのエンドポイント、DB の設定、GitHub Actions の CI は、まだ作らない。

## 前提

| 項目       | 内容                                                             |
| ---------- | ---------------------------------------------------------------- |
| 言語       | Go (バージョンは `go.mod` と `.tool-versions`)                   |
| 構成       | クリーンアーキテクチャ。依存の向きは golangci-lint の `depguard` |
| 通信       | HTTP/1.1 の REST と JSON。標準の `net/http`                      |
| テスト     | 標準の `testing`                                                 |
| API の定義 | OpenAPI 3.1.2 を手で書き、Swagger UI (コンテナ) で表示する       |
| ポート     | サーバー 28080、Swagger UI 28081 (`127.0.0.1` だけで開く)        |
| コマンド   | `just` のレシピにまとめる                                        |
| DB         | PostgreSQL と pgx、SQL は手で書く。設定はまだ作らない            |

**この表にない技術は、まだ決まっていない。** 勝手に選ばず、ユーザーに確かめる。

## 規約と文書の場所

規約は `.claude/rules/` にある。このファイルには再掲しない。規約を足したらこの表にも足す。

| ファイル                                | 内容                         | 読み込まれるとき      |
| --------------------------------------- | ---------------------------- | --------------------- |
| `.claude/rules/common/working.md`       | 作業の範囲、承認、検証、報告 | 常に                  |
| `.claude/rules/common/subagents.md`     | エージェントの使い分け       | 常に                  |
| `.claude/rules/common/writing.md`       | 日本語の書き方と書式         | 常に                  |
| `.claude/rules/code/comments.md`        | コメントの書き方             | 常に                  |
| `.claude/rules/code/justfile.md`        | justfile とシェルの書き方    | 常に                  |
| `.claude/rules/github/labels.md`        | ラベルの一覧                 | 常に                  |
| `.claude/rules/go/common.md`            | Go の共通の書き方            | Go のコードと設定     |
| `.claude/rules/go/architecture.md`      | 層と依存の向き               | `cmd/`、`internal/`   |
| `.claude/rules/go/http.md`              | HTTP サーバー                | `handler`、起動の処理 |
| `.claude/rules/go/test.md`              | テスト                       | `*_test.go`           |
| `.claude/rules/docs/writing.md`         | 文書の書き方                 | `docs/`、README       |
| `.claude/rules/claude/general.md`       | `CLAUDE.md`、権限、フック    | 設定とフック          |
| `.claude/rules/claude/rules.md`         | 規約の書き方                 | `.claude/rules/`      |
| `.claude/rules/claude/agents.md`        | エージェントの書き方         | `.claude/agents/`     |
| `.claude/rules/claude/skills.md`        | スキルの書き方               | `.claude/skills/`     |
| `.claude/rules/claude/retrospective.md` | スキルの振り返り             | `.claude/skills/`     |

API を足すか変えたら、`docs/api/load.openapi.yaml` を同じ PR で直す。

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
