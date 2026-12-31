# ghost-node-go

負荷テストの標的にする HTTP サーバー。Go の標準の `net/http` で作る。

## 作業の前に読む規約

- すべての作業: `.claude/rules/common/working.md`
- Go のコード: `.claude/rules/go/common.md`
- `cmd/`、`internal/`: `.claude/rules/go/architecture.md`
- handler と起動の処理: `.claude/rules/go/http.md`
- `*_test.go`: `.claude/rules/go/test.md`
- コメント (すべてのコードと設定): `.claude/rules/code/comments.md`

関係のない規約は読まない。

## 検証

Go のコードを変えたら、`just go-lint`、`just go-test`、`just go-mod-check` をすべて通す。書式の崩れは `just go-fmt` で直す (`just go-lint` は直さない)。

## コマンドとファイルの扱い

- 許可されたコマンドは、書いてあるとおりに 1 つずつ動かす。`2>&1`、`echo`、パイプ、`&&` を付けない (`cd <worktree> && just go-lint` は例外として可)
- ファイルを読むときは `read`、名前で探すときは `glob`、内容で探すときは `grep` のツールを使う。シェルの `cat`、`ls`、`find`、`grep` は使わない
- 同じ失敗が 3 回続いたら止めて報告する。効かなかった変更は元に戻す
- `go` や `gofmt` は直接動かさず、`just` のレシピを使う

## 終わる前の見直し

- ケース名が日本語か、指示にない公開の名前やファイルを足していないかを見る
- 規約の「検証」をすべて動かしたかを見る。動かせなかったものは「未実行」と報告する

## 禁止事項

- 頼まれていない変更をしない。ライブラリを勝手に足さない
- `main` へ直接コミット・push しない
- `rm -rf` を使わない
- `--no-verify` と `--no-gpg-sign` を使わない
- 機密情報と個人の情報を書かない
