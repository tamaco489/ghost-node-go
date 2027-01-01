#!/usr/bin/env python3
"""ループで pgrep -f を使い、プロセスを待つコマンドを断る。

同じ待ちが 2 つあると、お互いの文字列に当たり、永久に終わらないため。
うっかりを防ぐもので、安全の境界ではない。
引用符の中 (bash -c など) と、スクリプトの中は見ない。
直したら python3 .claude/hooks/endless_wait_test.py を実行する。
"""

import json
import re
import sys

HEREDOC = re.compile(r"<<-?\s*\\?(['\"]?)([\w.-]+)\1([^\n]*)\n.*?\n\s*\2(?=\n|$)", re.S)
# 左から順に読む。
# コメントの中の引用符や、引用符の中の # を、取り違えないため
TOKEN = re.compile(r"\\.|'[^']*'|\"(?:\\.|[^\"\\])*\"|(?:^|(?<=[\s;]))#[^\n]*", re.S)
# 二重引用符の中の $(...) と `...` は、コマンドとして動く。
# \` と \$ はただの文字なので、先に読み飛ばす
SUBSTITUTION = re.compile(r"\\.|\$\([^()]*(?:\([^()]*\)[^()]*)*\)|\$\([^)]*$|`[^`]*`?", re.S)
LOOP = re.compile(r"(?:^|[;&|\n({`!]|\b(?:do|then|else)\b)\s*(?:while|until)(?=[\s(])")
DO_DONE = re.compile(r"(?:^|(?<=[;&|\n(]))\s*(do|done)\b")
PGREP_FULL = re.compile(r"\bpgrep\b(?:\$\([^)]*\)|\d?>&\d|(?!\$\(|\d?>&\d)[^;|&\n)])*?\s(?:-[A-Za-z]*f[A-Za-z]*|--full)(?![\w-])")
ALWAYS = re.compile(r"\s*(?:true|false|:|\[\s+\w+\s+\]|\(\(\s*1\s*\)\))[\s;]*")

MESSAGE = (
    "ループで pgrep -f を使って待たない。同じ待ちが 2 つあると、お互いのコマンドに当たり合い、永久に終わらない。"
    "裏で動かしたコマンドは、完了の通知を待つ。ほかのプロセスを待つときは、始めに PID を控え、"
    "上限の回数を付けて待つ (例: for _ in $(seq 60); do kill -0 <PID> 2>/dev/null || break; sleep 5; done)。"
)


def strip_quotes(text):
    def replace(match):
        token = match.group(0)
        if token.startswith("#"):
            return ""
        if token.startswith('"'):
            parts = SUBSTITUTION.findall(token[1:-1])
            return "Q" + " ".join(strip_quotes(p) for p in parts)
        return "Q"

    return TOKEN.sub(replace, text)


def simplify(command):
    """引用符、コメント、heredoc の中身を取り除く。"""
    return strip_quotes(HEREDOC.sub(r"\3", command.replace("\\\n", " ")))


def waits_endlessly(command):
    text = simplify(command)
    if not PGREP_FULL.search(text):
        return False
    for loop in LOOP.finditer(text):
        begin = DO_DONE.search(text, loop.end())
        if not begin:
            continue
        condition = text[loop.end():begin.start()]
        if PGREP_FULL.search(condition):
            return True
        if ALWAYS.fullmatch(condition) and PGREP_FULL.search(text, begin.end(), end_of_loop(text, begin.end())):
            return True
    return False


def end_of_loop(text, start):
    """対になる done の位置を返す。内側のループの done は数えて飛ばす。"""
    depth = 1
    for word in DO_DONE.finditer(text, start):
        depth += 1 if word.group(1) == "do" else -1
        if depth == 0:
            return word.start()
    return len(text)


def main():
    try:
        command = json.load(sys.stdin)["tool_input"]["command"]
        found = waits_endlessly(command)
    except Exception:  # フックの不具合で、作業を止めない
        return 0
    if not found:
        return 0
    print(MESSAGE, file=sys.stderr)
    return 2


if __name__ == "__main__":
    sys.exit(main())
