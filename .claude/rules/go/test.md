---
paths:
  - "**/*_test.go"
  - "**/testdata/**"
---

# Go のテストの規約

## 対象

- 標準の `testing` だけで書くテスト

## 守ること

### テストを書くかどうか

- 型、コンパイラー、linter、DB の制約で足りるなら、テストを書かない。省いたときは、代わりに見つける検査の名前を報告に書く
- DB の制約違反を応答 (409 など) に変える処理と、競合、ロックは、テストで確かめる

### 層ごと

| 層           | 確かめ方                                   |
| ------------ | ------------------------------------------ |
| `domain`     | 値を渡して結果を比べる                     |
| `usecase`    | repository の interface の偽物を渡す       |
| `handler`    | `net/http/httptest` で要求を送る           |
| `repository` | 本物の PostgreSQL につなぐ結合テストにする |

### 書き方

- テーブル駆動テストは `map[string]struct{...}` で書き、キーを日本語のケース名にする。受ける値と断る値は、同じ map に並べる

```go
tests := map[string]struct {
	name string
	want bool
}{
	"英字だけの名前は受ける": {name: "alice", want: true},
	"空の名前は断る": {name: "", want: false},
}
```

- 応答のヘッダーは `rec.Result().Header` で確かめる。`rec.Header()` は `WriteHeader` のあとに付けたヘッダーも見えるため、実際には送られないものを見落とす
- 単体テストで `time.Sleep` しない
- 同時実行のテストは、開始を揃え、成功の数だけでなく結果ごとの合計も確かめる
- 別の goroutine で `t.Fatal` を呼ばない
- たまに落ちるテストを、再試行で通さない

## 検証

| 確認すること | コマンド       | ファイルの変更 |
| ------------ | -------------- | -------------- |
| テスト       | `just go-test` | なし           |

## 公式ドキュメント

- [testing](https://pkg.go.dev/testing) と [httptest](https://pkg.go.dev/net/http/httptest)
- [Data Race Detector](https://go.dev/doc/articles/race_detector): 同時実行のテストを書くとき
