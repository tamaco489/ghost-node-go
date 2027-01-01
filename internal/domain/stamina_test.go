package domain

import (
	"testing"
	"time"
)

func TestRecoverStamina(t *testing.T) {
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	tests := map[string]struct {
		value   int
		savedAt time.Time
		now     time.Time
		want    Stamina
	}{
		"0 秒で値は変わらない": {
			value:   10,
			savedAt: base,
			now:     base,
			want: Stamina{
				Value:  10,
				NextAt: base.Add(300 * time.Second),
				BaseAt: base,
			},
		},
		"300 秒に届かなければ回復しない": {
			value:   10,
			savedAt: base,
			now:     base.Add(299999 * time.Millisecond),
			want: Stamina{
				Value:  10,
				NextAt: base.Add(300 * time.Second),
				BaseAt: base,
			},
		},
		"300 秒ちょうどで 1 回復する": {
			value:   10,
			savedAt: base,
			now:     base.Add(300 * time.Second),
			want: Stamina{
				Value:  11,
				NextAt: base.Add(600 * time.Second),
				BaseAt: base.Add(300 * time.Second),
			},
		},
		"450 秒は 1 回復、次の起点は 300 秒後": {
			value:   10,
			savedAt: base,
			now:     base.Add(450 * time.Second),
			want: Stamina{
				Value:  11,
				NextAt: base.Add(600 * time.Second),
				BaseAt: base.Add(300 * time.Second),
			},
		},
		"599.999 秒は 1 回復、上限に届かない": {
			value:   98,
			savedAt: base,
			now:     base.Add(599999 * time.Millisecond),
			want: Stamina{
				Value:  99,
				NextAt: base.Add(600 * time.Second),
				BaseAt: base.Add(300 * time.Second),
			},
		},
		"600 秒で上限に届く": {
			value:   98,
			savedAt: base,
			now:     base.Add(600 * time.Second),
			want: Stamina{
				Value:  100,
				NextAt: time.Time{},
				BaseAt: base.Add(600 * time.Second),
			},
		},
		"上限の値は減らさない": {
			value:   100,
			savedAt: base,
			now:     base.Add(300 * time.Second),
			want: Stamina{
				Value:  100,
				NextAt: time.Time{},
				BaseAt: base.Add(300 * time.Second),
			},
		},
		"上限を超えた値は減らさない": {
			value:   200,
			savedAt: base,
			now:     base.Add(300 * time.Second),
			want: Stamina{
				Value:  200,
				NextAt: time.Time{},
				BaseAt: base.Add(300 * time.Second),
			},
		},
		"負の時間は経過 0 秒とみなす": {
			value:   10,
			savedAt: base,
			now:     base.Add(-300 * time.Second),
			want: Stamina{
				Value:  10,
				NextAt: base.Add(300 * time.Second),
				BaseAt: base,
			},
		},
		"1970 年から 8999 年までで上限に届く": {
			value:   0,
			savedAt: time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC),
			now:     time.Date(8999, 1, 1, 0, 0, 0, 0, time.UTC),
			want: Stamina{
				Value:  100,
				NextAt: time.Time{},
				BaseAt: time.Date(8999, 1, 1, 0, 0, 0, 0, time.UTC),
			},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got := RecoverStamina(tc.value, tc.savedAt, tc.now)
			if got != tc.want {
				t.Errorf("RecoverStamina = %+v, want %+v", got, tc.want)
			}
		})
	}
}
