package clock

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// fakeReal は、テストから進められる偽の実時間。
type fakeReal struct {
	mu sync.Mutex
	t  time.Time
}

func (f *fakeReal) now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.t
}

func (f *fakeReal) advance(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.t = f.t.Add(d)
}

var start = time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)

func newFixture() (*fakeReal, *Clock) {
	f := &fakeReal{t: start}
	return f, New(f.now)
}

func TestNewStartsRealClock(t *testing.T) {
	f, c := newFixture()
	f.advance(5 * time.Second)

	mode, got := c.State()
	if mode != ModeReal {
		t.Errorf("mode = %v, want %v", mode, ModeReal)
	}
	if want := f.now(); !got.Equal(want) {
		t.Errorf("State() time = %v, want %v", got, want)
	}
}

func TestFixedDoesNotMoveWithRealTime(t *testing.T) {
	f, c := newFixture()
	fixedAt := time.Date(2020, 6, 15, 12, 0, 0, 0, time.UTC)
	c.Fix(fixedAt)

	f.advance(time.Hour)
	if got := c.Now(); !got.Equal(fixedAt) {
		t.Errorf("Now() = %v, want %v", got, fixedAt)
	}
}

func TestOffsetMovesWithRealTime(t *testing.T) {
	f, c := newFixture()
	c.Offset(3600)

	if got, want := c.Now(), start.Add(time.Hour); !got.Equal(want) {
		t.Errorf("Now() right after Offset = %v, want %v", got, want)
	}

	f.advance(10 * time.Second)
	if got, want := c.Now(), start.Add(time.Hour+10*time.Second); !got.Equal(want) {
		t.Errorf("Now() after 10s = %v, want %v", got, want)
	}
}

func TestOffsetAddsUpWhenRepeated(t *testing.T) {
	f, c := newFixture()
	c.Offset(60)
	c.Offset(120)

	if got, want := c.Now(), start.Add(180*time.Second); !got.Equal(want) {
		t.Errorf("Now() after two Offset calls = %v, want %v", got, want)
	}

	f.advance(5 * time.Second)
	if got, want := c.Now(), start.Add(185*time.Second); !got.Equal(want) {
		t.Errorf("Now() after two Offset calls and 5s = %v, want %v", got, want)
	}
}

func TestFixedToOffsetStartsFromFixedTime(t *testing.T) {
	f, c := newFixture()
	fixedAt := time.Date(2020, 6, 15, 12, 0, 0, 0, time.UTC)
	c.Fix(fixedAt)

	f.advance(time.Hour)
	c.Offset(10)
	if got, want := c.Now(), fixedAt.Add(10*time.Second); !got.Equal(want) {
		t.Errorf("Now() right after Offset = %v, want %v", got, want)
	}

	f.advance(5 * time.Second)
	if got, want := c.Now(), fixedAt.Add(15*time.Second); !got.Equal(want) {
		t.Errorf("Now() after 5s = %v, want %v", got, want)
	}
}

func TestRealReturnsRealTimeAfterOffset(t *testing.T) {
	f, c := newFixture()
	c.Offset(100)

	f.advance(5 * time.Second)
	c.Real()

	mode, got := c.State()
	if mode != ModeReal {
		t.Errorf("mode = %v, want %v", mode, ModeReal)
	}
	if want := f.now(); !got.Equal(want) {
		t.Errorf("Now() after Real = %v, want %v", got, want)
	}
}

func TestTruncatesBelowMillisecond(t *testing.T) {
	tests := map[string]struct {
		in   time.Time
		want time.Time
	}{
		"ナノ秒が 0 のとき、そのまま": {
			in:   time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
			want: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
		},
		"マイクロ秒を切り捨てる": {
			in:   time.Date(2027, 1, 1, 0, 0, 0, 123456789, time.UTC),
			want: time.Date(2027, 1, 1, 0, 0, 0, 123000000, time.UTC),
		},
		"999 ミリ秒の末尾を切り上げない": {
			in:   time.Date(2027, 1, 1, 0, 0, 0, 999999999, time.UTC),
			want: time.Date(2027, 1, 1, 0, 0, 0, 999000000, time.UTC),
		},
		"別のタイムゾーンでも同じ瞬間で切り捨てる": {
			in:   time.Date(2027, 1, 1, 9, 0, 0, 500999999, time.FixedZone("JST", 9*3600)),
			want: time.Date(2027, 1, 1, 9, 0, 0, 500000000, time.FixedZone("JST", 9*3600)),
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			_, c := newFixture()
			c.Fix(tc.in)
			if got := c.Now(); !got.Equal(tc.want) {
				t.Errorf("Now() = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestConcurrentStateIsSameInstant は、同時の State が
// 状態と時刻の同じ時点の組を返すかを確かめる。
// 実時間は止めてあるので、ModeFixed なら fixedAt、
// ModeReal なら start になる。
func TestConcurrentStateIsSameInstant(t *testing.T) {
	_, c := newFixture()
	fixedAt := time.Date(2020, 6, 15, 12, 0, 0, 0, time.UTC)

	const (
		readers  = 8
		reads    = 1000
		writers  = 4
		switches = 500
		modeCnt  = 3
	)

	var (
		wg       sync.WaitGroup
		begin    = make(chan struct{})
		counts   [modeCnt]atomic.Int64
		mismatch atomic.Int64
	)

	for range readers {
		wg.Go(func() {
			<-begin
			for range reads {
				mode, got := c.State()
				counts[mode].Add(1)
				if !sameInstant(mode, got, fixedAt) {
					mismatch.Add(1)
				}
			}
		})
	}

	for w := range writers {
		wg.Go(func() {
			<-begin
			for i := range switches {
				switch (w + i) % 3 {
				case 0:
					c.Fix(fixedAt)
				case 1:
					c.Real()
				default:
					c.Offset(0)
				}
			}
		})
	}

	close(begin)
	wg.Wait()

	if n := mismatch.Load(); n != 0 {
		t.Errorf("状態と時刻が同じ時点でない組の数 = %d, want 0", n)
	}

	var total int64
	for i := range counts {
		total += counts[i].Load()
	}
	if want := int64(readers * reads); total != want {
		t.Errorf("読み取りの合計 = %d, want %d", total, want)
	}
}

// sameInstant は、組が正しいかを返す。
// Offset(0) は、切り替えた時点の時刻をそのまま返すので、
// 直前が Fix なら fixedAt、Real なら start になる。
func sameInstant(mode Mode, got, fixedAt time.Time) bool {
	switch mode {
	case ModeFixed:
		return got.Equal(fixedAt)
	case ModeReal:
		return got.Equal(start)
	case ModeOffset:
		return got.Equal(fixedAt) || got.Equal(start)
	default:
		return false
	}
}

// TestConcurrentOffsetKeepsEverySecond は、同時の Offset で
// 足し算が失われないかを確かめる。
// 実時間は止めてあるので、すべての足し算が残れば、
// start に全部の秒数を足した時刻になる。
func TestConcurrentOffsetKeepsEverySecond(t *testing.T) {
	_, c := newFixture()

	const (
		goroutines = 8
		each       = 500
	)

	var (
		wg    sync.WaitGroup
		begin = make(chan struct{})
	)
	for range goroutines {
		wg.Go(func() {
			<-begin
			for range each {
				c.Offset(1)
			}
		})
	}

	close(begin)
	wg.Wait()

	if got, want := c.Now(), start.Add(goroutines*each*time.Second); !got.Equal(want) {
		t.Errorf("Now() after concurrent Offset = %v, want %v", got, want)
	}
}
