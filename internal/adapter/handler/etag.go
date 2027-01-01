package handler

import (
	"strings"
)

// matchesETag は ifNoneMatch の中に etag と一致するものがあるかを調べる。
func matchesETag(ifNoneMatch, etag string) bool {
	cleaned := strings.Trim(ifNoneMatch, " \t")
	if cleaned == "*" {
		return true
	}

	baseETag := strings.TrimPrefix(etag, "W/")

	for token := range strings.SplitSeq(cleaned, ",") {
		token = strings.Trim(token, " \t")
		token = strings.TrimPrefix(token, "W/")
		if token == baseETag {
			return true
		}
	}

	return false
}
