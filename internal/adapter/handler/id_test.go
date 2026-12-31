package handler

import (
	"math"
	"testing"
)

func TestParseID(t *testing.T) {
	tests := map[string]struct {
		input string
		want  int64
		ok    bool
	}{
		"最小の 1 は受ける":     {input: "1", want: 1, ok: true},
		"途中の 0 は受ける":     {input: "10", want: 10, ok: true},
		"int64 の最大値は受ける": {input: "9223372036854775807", want: math.MaxInt64, ok: true},
		"空文字は断る":         {input: ""},
		"先頭の 0 は断る":      {input: "0"},
		"先頭ゼロは断る":        {input: "01"},
		"プラス記号は断る":       {input: "+1"},
		"マイナス記号は断る":      {input: "-1"},
		"先頭空白は断る":        {input: " 1"},
		"文字混在は断る":        {input: "1a"},
		"小数は断る":          {input: "1.0"},
		"全角数字は断る":        {input: "１"},
		"オーバーフローは断る":     {input: "9223372036854775808"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, ok := parseID(tt.input)
			if got != tt.want || ok != tt.ok {
				t.Errorf("parseID(%q) = %d, %t, want %d, %t", tt.input, got, ok, tt.want, tt.ok)
			}
		})
	}
}
