#!/usr/bin/env python3
"""endless-wait.py の試験。

リポジトリのルートで python3 .claude/hooks/endless_wait_test.py を実行する。
"""

import json
import os
import subprocess
import sys

HOOK = os.path.join(os.path.dirname(os.path.abspath(__file__)), "endless-wait.py")

BLOCKED = [
    "while pgrep -f 'x/mutate.py' >/dev/null; do sleep 10; done",
    "while pgrep -f x >/dev/null; do sleep 10; done; echo done",
    "until ! pgrep -f x; do sleep 1; done",
    "while ! pgrep -f server; do sleep 1; done",
    "while pgrep -fl x; do sleep 1; done",
    "while pgrep -u me -f x; do sleep 1; done",
    'while [ -n "$(pgrep -f x)" ]; do sleep 1; done',
    'while [ -n "$(pgrep -f "a b")" ]; do sleep 1; done',
    "while true; do pgrep -f x || break; sleep 5; done",
    "while :; do sleep 5; pgrep -f x || break; done",
    "cd /tmp && while pgrep -f x\ndo\n  sleep 1\ndone",
    "sleep 1; (while pgrep -f x; do sleep 1; done) &",
    "for i in 1 2; do while pgrep -f x; do sleep 1; done; done",
    "while pgrep --full x; do sleep 1; done",
    "! while pgrep -f x; do sleep 1; done",
    "while pgrep -u $(id -u) -f x; do sleep 1; done",
    "while pgrep 2>&1 -f x; do sleep 1; done",
    "while pgrep \\\n -f x; do sleep 1; done",
    "ls && \\\n  while pgrep -f x; do sleep 1; done",
    'while [ "x$(pgrep -f x)" != x ]; do sleep 1; done',
    'while [ -n " $(pgrep -f x)" ]; do sleep 1; done',
    'while [ -n "`pgrep -f x`" ]; do sleep 1; done',
    "while true; do for i in 1 2; do sleep 1; done; pgrep -f x || break; done",
    "while true; do echo done; pgrep -f x || break; done",
    "while [ 1 ]; do pgrep -f x || break; done",
    "while ((1)); do pgrep -f x || break; done",
    "# don't\nwhile pgrep -f x; do sleep 1; done # it's",
    "echo it\\'s; while pgrep -f x; do sleep 1; done; echo it\\'s",
]

ALLOWED = [
    "pgrep -f x",
    "pgrep -fl llama-server | cut -c1-80",
    "if pgrep -f x; then echo 動いている; fi",
    "while pgrep -x mutate; do sleep 1; done",
    "while pgrep -F x.pid; do sleep 1; done",
    "while kill -0 123 2>/dev/null; do sleep 1; done",
    "for _ in $(seq 60); do pgrep -f x || break; sleep 1; done",
    "until [ -e run.done ]; do sleep 2; done; pgrep -f x",
    'while read -r name; do pgrep -f "$name"; done < names.txt',
    "git commit -m 'while pgrep -f x; do sleep 1; done を断る'",
    'echo "while pgrep -f x; do sleep 1; done"',
    "cat > a.md <<'E'\nwhile pgrep -f x; do sleep 1; done\nE\nls",
    "# while pgrep -f x; do sleep 1; done\nls",
    "grep -rn 'pgrep -f' .claude",
    "git commit -m 'fix; while pgrep -f x; do sleep 1; done'",
    'git commit -m "fix; while pgrep -f x; do sleep 1; done"',
    """git commit -m "$(printf 'a; while pgrep -f x; do sleep 1; done')" """,
    'git commit -m "fix: \\`while pgrep -f x; do sleep 1; done\\` を断る"',
    'git commit -m "fix: \\$(while pgrep -f x; do sleep 1; done) を断る"',
    "# 例; while pgrep -f x; do sleep 1; done\nls",
    "cat > a.md <<'END-OF'\nwhile pgrep -f x; do sleep 1; done\nEND-OF\nls",
    "cat > a.md <<\\EOF\nwhile pgrep -f x; do sleep 1; done\nEOF\nls",
    "while true; do sleep 1; break; done; pgrep -f x",
]


def run(raw):
    return subprocess.run([sys.executable, "-I", HOOK], input=raw, text=True, capture_output=True).returncode


def main():
    cases = [(c, 2) for c in BLOCKED] + [(c, 0) for c in ALLOWED]
    failed = [(c, want) for c, want in cases if run(json.dumps({"tool_name": "Bash", "tool_input": {"command": c}})) != want]
    if run("x") != 0:
        failed.append(("読めない入力", 0))
    for command, want in failed:
        print("NG: {}べきコマンド: {}".format("止める" if want else "通す", command))
    print("{} 件中 {} 件が失敗".format(len(cases) + 1, len(failed)))
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
