---
paths:
  - "**/*.go"
  - "go.{mod,sum}"
  - ".golangci.{yml,yaml}"
---

# Go の共通の規約

## 対象

- すべての Go のコード
- 層と依存の向きは `.claude/rules/go/architecture.md`、HTTP は `.claude/rules/go/http.md`、テストは `.claude/rules/go/test.md` も読む

## 守ること

### 書き方

- エラーは `fmt.Errorf("...: %w", err)` で包み、`errors.Is` と `errors.As` で分ける。文章で分けない
- エラーを返すときは、ほかの戻り値に値を入れない
- 失敗する場合を先に返し、`else` を使わない。値を対応させるだけの分岐は `map` にする
- 1 つのファイルには 1 つの役割だけを置き、テストのファイルも同じ分け方にする
- `os.Exit` と `log.Fatal` は `main` だけで使う。どちらも `defer` を動かさない

### 並行処理と時刻

- `context.Context` は第 1 引数で渡し、構造体に保存しない
- goroutine は、止め方と、終わりを待つ所を決めてから作る
- 時刻と乱数は、差し替えられる形で受け取る

### 数値

- 外から来た数は、計算の前に範囲を確かめる。整数のあふれは、エラーにならずに値が回る

### 機密情報

- ログと応答に、トークン、接続文字列、DB のエラーの文章を出さない。ログは `log/slog` で出す

## 検証

| 確認すること | コマンド            | ファイルの変更 |
| ------------ | ------------------- | -------------- |
| 書式を直す   | `just go-fmt`       | あり           |
| 書式と lint  | `just go-lint`      | なし           |
| テスト       | `just go-test`      | なし           |
| 依存の過不足 | `just go-mod-check` | なし           |

## 公式ドキュメント

- [Effective Go](https://go.dev/doc/effective_go) と [Code Review Comments](https://go.dev/wiki/CodeReviewComments): 書き方に迷ったとき
