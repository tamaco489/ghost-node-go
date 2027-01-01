package handler

import (
	"errors"
	"fmt"
	"math"
	"strconv"
)

type page struct {
	number int64
	size   int64
	// offset は読み飛ばす件数。offsetOverflow が true のときは 0。
	offset         int64
	offsetOverflow bool
}

// parsePage は、query の page と page_size を読む。
// defaultSize と maxSize は 1 以上で、defaultSize ≦ maxSize を呼ぶ側が守る。
func parsePage(query map[string]string, defaultSize, maxSize int64) (page, error) {
	p := page{number: 1, size: defaultSize}

	if v, ok := query["page"]; ok {
		n, ok := parsePositive(v)
		if !ok {
			return page{}, errors.New("page must be an integer of 1 or more")
		}
		p.number = n
	}

	if v, ok := query["page_size"]; ok {
		s, ok := parsePositive(v)
		if !ok || s > maxSize {
			return page{}, fmt.Errorf("page_size must be an integer from 1 to %d", maxSize)
		}
		p.size = s
	}

	if p.number-1 > math.MaxInt64/p.size {
		p.offsetOverflow = true
		return p, nil
	}

	p.offset = (p.number - 1) * p.size
	return p, nil
}

// parsePositive は、数字だけの 1 以上の値を読む。
// parseID と違い、先頭の 0 を受ける。
func parsePositive(s string) (int64, bool) {
	if len(s) == 0 {
		return 0, false
	}

	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, false
		}
	}

	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, false
	}

	if n < 1 {
		return 0, false
	}

	return n, true
}
