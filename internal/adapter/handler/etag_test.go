package handler

import "testing"

func TestMatchesETag(t *testing.T) {
	tests := map[string]struct {
		ifNoneMatch string
		etag        string
		want        bool
	}{
		"同じ ETag は一致する":         {ifNoneMatch: `"abc123"`, etag: `"abc123"`, want: true},
		"弱い ETag は W/ を取って比べる":  {ifNoneMatch: `W/"abc123"`, etag: `"abc123"`, want: true},
		"今の ETag が弱くても一致する":     {ifNoneMatch: `"abc123"`, etag: `W/"abc123"`, want: true},
		"2 つ目が合えば一致する":          {ifNoneMatch: `"x", "abc123"`, etag: `"abc123"`, want: true},
		"コンマのあとに空白がなくても一致する":    {ifNoneMatch: `"x","abc123"`, etag: `"abc123"`, want: true},
		"アスタリスクは一致する":           {ifNoneMatch: `*`, etag: `"abc123"`, want: true},
		"引用符のない要素があっても次の要素を調べる": {ifNoneMatch: `abc, "abc123"`, etag: `"abc123"`, want: true},
		"空の文字列は一致しない":           {ifNoneMatch: ``, etag: `"abc123"`, want: false},
		"引用符がなければ一致しない":         {ifNoneMatch: `abc123`, etag: `"abc123"`, want: false},
		"途中まで同じでも一致しない":         {ifNoneMatch: `"abc12"`, etag: `"abc123"`, want: false},
		"大文字と小文字は区別する":          {ifNoneMatch: `"ABC123"`, etag: `"abc123"`, want: false},
		"小文字の w/ は取らない":         {ifNoneMatch: `w/"abc123"`, etag: `"abc123"`, want: false},
		"閉じる引用符がなければ一致しない":      {ifNoneMatch: `"abc123`, etag: `"abc123"`, want: false},
		"前後のタブと空白は無視する":         {ifNoneMatch: "\t\"abc123\" ", etag: `"abc123"`, want: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := matchesETag(tt.ifNoneMatch, tt.etag)
			if got != tt.want {
				t.Errorf("matchesETag(%q, %q) = %t, want %t", tt.ifNoneMatch, tt.etag, got, tt.want)
			}
		})
	}
}
