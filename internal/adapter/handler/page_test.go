package handler

import (
	"math"
	"testing"
)

func TestParsePage(t *testing.T) {
	tests := map[string]struct {
		query   map[string]string
		want    page
		wantErr string
	}{
		"引数がなければ既定値になる":            {query: map[string]string{}, want: page{number: 1, size: 20, offset: 0}},
		"2 ページ目の位置を返す":             {query: map[string]string{"page": "2", "page_size": "30"}, want: page{number: 2, size: 30, offset: 30}},
		"先頭の 0 も受ける":               {query: map[string]string{"page": "01", "page_size": "010"}, want: page{number: 1, size: 10, offset: 0}},
		"上限ちょうどの page_size を受ける":   {query: map[string]string{"page_size": "100"}, want: page{number: 1, size: 100, offset: 0}},
		"知らない名前は無視する":              {query: map[string]string{"other": "x"}, want: page{number: 1, size: 20, offset: 0}},
		"位置がちょうど収まる":               {query: map[string]string{"page": "9223372036854775807", "page_size": "1"}, want: page{number: math.MaxInt64, size: 1, offset: math.MaxInt64 - 1}},
		"位置が int64 を超えると分かる":       {query: map[string]string{"page": "9223372036854775807", "page_size": "100"}, want: page{number: math.MaxInt64, size: 100, offsetOverflow: true}},
		"位置が int64 の最大値と同じなら収まる":   {query: map[string]string{"page": "1317624576693539402", "page_size": "7"}, want: page{number: 1317624576693539402, size: 7, offset: math.MaxInt64}},
		"掛けた結果が 0 に戻る大きさでも超えると分かる": {query: map[string]string{"page": "4611686018427387905", "page_size": "4"}, want: page{number: 4611686018427387905, size: 4, offsetOverflow: true}},
		"空の page は断る":              {query: map[string]string{"page": ""}, wantErr: "page must be an integer of 1 or more"},
		"0 の page は断る":             {query: map[string]string{"page": "0"}, wantErr: "page must be an integer of 1 or more"},
		"プラスの付いた page は断る":         {query: map[string]string{"page": "+1"}, wantErr: "page must be an integer of 1 or more"},
		"マイナスの page は断る":           {query: map[string]string{"page": "-1"}, wantErr: "page must be an integer of 1 or more"},
		"数字でない page は断る":           {query: map[string]string{"page": "1a"}, wantErr: "page must be an integer of 1 or more"},
		"int64 を超える page は断る":      {query: map[string]string{"page": "9223372036854775808"}, wantErr: "page must be an integer of 1 or more"},
		"空の page_size は断る":         {query: map[string]string{"page_size": ""}, wantErr: "page_size must be an integer from 1 to 100"},
		"0 の page_size は断る":        {query: map[string]string{"page_size": "0"}, wantErr: "page_size must be an integer from 1 to 100"},
		"上限の 1 つ上の page_size は断る":  {query: map[string]string{"page_size": "101"}, wantErr: "page_size must be an integer from 1 to 100"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := parsePage(tt.query, 20, 100)
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Errorf("parsePage(%v) error = %v, want %q", tt.query, err, tt.wantErr)
				}
				if got != (page{}) {
					t.Errorf("parsePage(%v) = %+v, want the zero value", tt.query, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("parsePage(%v) error = %v, want nil", tt.query, err)
			}
			if got != tt.want {
				t.Errorf("parsePage(%v) = %+v, want %+v", tt.query, got, tt.want)
			}
		})
	}
}

// 既定値と上限は、渡した値を使う。
func TestParsePageUsesGivenSizes(t *testing.T) {
	got, err := parsePage(map[string]string{}, 5, 10)
	if err != nil || got.size != 5 {
		t.Errorf("parsePage() = %+v, %v, want size 5", got, err)
	}
	if _, err := parsePage(map[string]string{"page_size": "11"}, 5, 10); err == nil {
		t.Error("parsePage(page_size=11) error = nil, want an error")
	}
}
