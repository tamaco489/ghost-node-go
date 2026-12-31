package domain

import (
	"testing"
	"time"
)

func TestJapanDate(t *testing.T) {
	tests := map[string]struct {
		in    time.Time
		wantY int
		wantM time.Month
		wantD int
	}{
		"UTC 14:59:59.999 は同じ日のまま": {
			in:    time.Date(2026, 12, 31, 14, 59, 59, 999000000, time.UTC),
			wantY: 2026,
			wantM: 12,
			wantD: 31,
		},
		"UTC 15:00 で日本時間の年が変わる": {
			in:    time.Date(2026, 12, 31, 15, 0, 0, 0, time.UTC),
			wantY: 2027,
			wantM: 1,
			wantD: 1,
		},
		"日本時間の昼は同じ日のまま": {
			in:    time.Date(2026, 12, 31, 14, 59, 59, 999000000, time.FixedZone("JST", 9*60*60)),
			wantY: 2026,
			wantM: 12,
			wantD: 31,
		},
		"日本時間の元日の朝は元日": {
			in:    time.Date(2027, 1, 1, 6, 0, 0, 0, time.FixedZone("JST", 9*60*60)),
			wantY: 2027,
			wantM: 1,
			wantD: 1,
		},
		"日本時間の 23:59:59.999 は同じ日のまま": {
			in:    time.Date(2026, 12, 31, 23, 59, 59, 999000000, time.FixedZone("JST", 9*60*60)),
			wantY: 2026,
			wantM: 12,
			wantD: 31,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			gotY, gotM, gotD := JapanDate(tc.in)
			if gotY != tc.wantY || gotM != tc.wantM || gotD != tc.wantD {
				t.Errorf("JapanDate = (%d, %d, %d), want (%d, %d, %d)", gotY, gotM, gotD, tc.wantY, tc.wantM, tc.wantD)
			}
		})
	}
}

func TestFormatTime(t *testing.T) {
	tests := map[string]struct {
		in   time.Time
		want string
	}{
		"ミリ秒が 0 でも .000 が付く": {
			in:   time.Date(2026, 12, 24, 4, 0, 0, 0, time.UTC),
			want: "2026-12-24T04:00:00.000Z",
		},
		"ミリ秒をそのまま書く": {
			in:   time.Date(2026, 12, 24, 4, 0, 0, 123000000, time.UTC),
			want: "2026-12-24T04:00:00.123Z",
		},
		"ミリ秒より下は切り捨てる": {
			in:   time.Date(2026, 12, 24, 4, 0, 0, 123900000, time.UTC),
			want: "2026-12-24T04:00:00.123Z",
		},
		"日本時間の時刻は UTC に直す": {
			in:   time.Date(2026, 12, 24, 13, 0, 0, 0, time.FixedZone("JST", 9*60*60)),
			want: "2026-12-24T04:00:00.000Z",
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got := FormatTime(tc.in)
			if got != tc.want {
				t.Errorf("FormatTime = %q, want %q", got, tc.want)
			}
		})
	}
}
