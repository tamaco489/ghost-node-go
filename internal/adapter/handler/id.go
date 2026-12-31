package handler

import (
	"strconv"
)

// parseID は ID の文字列を int64 にパースする。
// 1 以上の 10 進整数だけを受け、符号、先頭の 0、空白、範囲外を断る。
func parseID(s string) (int64, bool) {
	if len(s) == 0 {
		return 0, false
	}

	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, false
		}
	}

	if len(s) > 1 && s[0] == '0' {
		return 0, false
	}

	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, false
	}

	if n <= 0 {
		return 0, false
	}

	return n, true
}
