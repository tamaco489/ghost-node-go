# justfile とシェルの書き方

## justfile

- レシピの中身は、1 つのコマンドを呼ぶだけにする
- 条件分岐、ループ、引数の検査を含む処理は `scripts/<名前>.sh` に切り出し、レシピはそれを呼ぶだけにする。shebang のレシピと `[script]` のレシピは使わない
- レシピの引数をコマンドに渡すときは `{{ quote(name) }}` のように `quote()` で囲む。囲まないと、引数の中の `;` より後ろがコマンドとして実行される
- レシピには `[group('<領域>')]` を付ける。`default` と、名前が `_` で始まるレシピには付けない
- レシピの直前 (属性があれば、その前) に、何をするかを 1 行のコメントで書く
- ファイルを書き換えるレシピを足すときは、名前が `.claude/hooks/reviewer-readonly.py` の `JUST_WRITES` に当てはまらないなら足し、その試験 `.claude/hooks/reviewer_readonly_test.py` にも例を足す。レビュー役がそのレシピを実行できないようにするため

## シェルのファイルの書き方

- 先頭に、何をするか、どのレシピから呼ぶか、使い方を書く
- `set -euo pipefail` を付け、引数の数を確かめてから使う
- 実行の権限 (`chmod +x`) を付けてコミットする
- `local x` と `x=$(command)` を分ける。1 行で書くと、コマンドの終了コードが消える
- `else` と `elif` を使わない。正しくない場合を先に片付け、本来の流れを一番浅い所に置く

## 公式ドキュメント

- [Just Programmer's Manual](https://just.systems/man/en/): レシピの書き方と `quote()`
- [ShellCheck の SC2155](https://www.shellcheck.net/wiki/SC2155): 宣言と代入を分ける理由
