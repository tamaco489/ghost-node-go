#!/usr/bin/env bash
# .claude/hooks/ にある試験をすべて動かす。
# 1 つが失敗しても残りを動かし、最後に失敗を返す。
# justfile の hooks-test から呼ぶ。
# 使い方: scripts/hooks-test.sh
set -euo pipefail

if [ "$#" -ne 0 ]; then
  echo "使い方: scripts/hooks-test.sh" >&2
  exit 1
fi

cd "$(dirname "$0")/.."

status=0
for file in .claude/hooks/*_test.py; do
  echo "$file"
  python3 "$file" || status=1
done
exit "$status"
