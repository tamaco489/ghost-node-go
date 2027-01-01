package handler

import (
	"maps"
	"testing"
)

func TestParseQuery(t *testing.T) {
	tests := map[string]struct {
		input   string
		want    map[string]string
		wantErr string
	}{
		"空の文字列は空になる":     {input: "", want: map[string]string{}},
		"2 つの名前を読む":      {input: "a=1&b=2", want: map[string]string{"a": "1", "b": "2"}},
		"プラスは空白に変えない":    {input: "q=a+b", want: map[string]string{"q": "a+b"}},
		"名前のプラスも空白に変えない": {input: "a+b=1", want: map[string]string{"a+b": "1"}},
		"名前と値を復号する":      {input: "%61=%20x", want: map[string]string{"a": " x"}},
		"復号した記号では分けない":   {input: "a=1%262%3D3", want: map[string]string{"a": "1&2=3"}},
		"2 つ目の = は値に入る":  {input: "a=b=c", want: map[string]string{"a": "b=c"}},
		"= がなければ値は空になる":  {input: "a", want: map[string]string{"a": ""}},
		"空の部分は飛ばす":       {input: "&&a=1&", want: map[string]string{"a": "1"}},
		"同じ名前は断る":        {input: "a=1&a=2", wantErr: "query has a duplicate name"},
		"復号して同じになる名前は断る": {input: "a=1&%61=2", wantErr: "query has a duplicate name"},
		"名前の壊れた % は断る":   {input: "%zz=1", wantErr: "query has an invalid percent encoding"},
		"値の壊れた % は断る":    {input: "a=%2", wantErr: "query has an invalid percent encoding"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := parseQuery(tt.input)
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Errorf("parseQuery(%q) error = %v, want %q", tt.input, err, tt.wantErr)
				}
				if got != nil {
					t.Errorf("parseQuery(%q) = %+v, want the zero value", tt.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseQuery(%q) error = %v, want nil", tt.input, err)
			}
			if !maps.Equal(got, tt.want) {
				t.Errorf("parseQuery(%q) = %+v, want %+v", tt.input, got, tt.want)
			}
		})
	}
}
