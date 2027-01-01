package handler

import (
	"errors"
	"net/url"
	"strings"
)

// parseQuery は URL クエリ文字列を map[string]string に分解する。
// & で区切り、= で名前と値に分け、%XX を復号する。
// url.ParseQuery や r.URL.Query() は使わない。これらは + を空白に変えるため。
func parseQuery(rawQuery string) (map[string]string, error) {
	result := make(map[string]string)

	for part := range strings.SplitSeq(rawQuery, "&") {
		if part == "" {
			continue
		}

		name, value, found := strings.Cut(part, "=")
		if !found {
			value = ""
		}

		unescapedName, err := url.PathUnescape(name)
		if err != nil {
			return nil, errors.New("query has an invalid percent encoding")
		}

		unescapedValue, err := url.PathUnescape(value)
		if err != nil {
			return nil, errors.New("query has an invalid percent encoding")
		}

		if _, exists := result[unescapedName]; exists {
			return nil, errors.New("query has a duplicate name")
		}

		result[unescapedName] = unescapedValue
	}

	return result, nil
}
