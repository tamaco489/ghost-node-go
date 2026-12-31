# ghost-node-go

負荷テストの標的にする HTTP サーバー。Go の標準の `net/http` で作る。

## 作業の前に読む規約

- すべての作業: `.claude/rules/common/working.md`
- Go のコード: `.claude/rules/go/common.md`
- `cmd/`、`internal/`: `.claude/rules/go/architecture.md`
- handler と起動の処理: `.claude/rules/go/http.md`
- `*_test.go`: `.claude/rules/go/test.md`

関係のない規約は読まない。

## 検証

Go のコードを変えたら、`just go-lint`、`just go-test`、`just go-mod-check` をすべて通す。書式の崩れは `just go-fmt` で直す (`just go-lint` は直さない)。

## 禁止事項

- 頼まれていない変更をしない。ライブラリを勝手に足さない
- `main` へ直接コミット・push しない
- `rm -rf` を使わない
- `--no-verify` と `--no-gpg-sign` を使わない
- 機密情報と個人の情報を書かない
