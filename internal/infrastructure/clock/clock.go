// Package clock は、止めたり進めたりできる時計を提供する。
// 日付の切り替わりや期限切れを、時間の経過を待たずに確かめるために使う。
package clock

import (
	"sync"
	"time"
)

// Mode は時計の状態を表す。
type Mode int

const (
	// ModeReal は実時間を返す。始めの状態。
	ModeReal Mode = iota
	// ModeFixed は指定した時刻で止まる。
	ModeFixed
	// ModeOffset は切り替えたときの時刻に秒数を足し、実時間と同じ速さで進む。
	ModeOffset
)

// precision は返す時刻の精度。これより細かい部分は切り捨てる。
const precision = time.Millisecond

// Clock は時計の状態と時刻を持つ。複数の goroutine から同時に使える。
type Clock struct {
	now func() time.Time

	mu     sync.RWMutex
	mode   Mode
	fixed  time.Time // ModeFixed で止まっている時刻
	base   time.Time // ModeOffset で、anchor の時点の時計の時刻
	anchor time.Time // ModeOffset で、base に対応する実時間
}

// New は、もとの実時間を now から受け取る時計を返す。
// now は nil にできない。始めの状態は ModeReal。
func New(now func() time.Time) *Clock {
	return &Clock{now: now, mode: ModeReal}
}

// Now は、今の時刻をミリ秒より下を切り捨てて返す。
func (c *Clock) Now() time.Time {
	_, t := c.State()
	return t
}

// State は、今の状態と時刻を同じ時点の組で返す。
func (c *Clock) State() (Mode, time.Time) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.mode, c.at(c.now()).Truncate(precision)
}

// Real は、実時間を返す状態に戻す。
func (c *Clock) Real() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.mode = ModeReal
}

// Fix は、時計を t で止める。過去の時刻も指定できる。
func (c *Clock) Fix(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.mode = ModeFixed
	c.fixed = t
}

// Offset は、今の時計の時刻に seconds 秒を足す。
// そこから実時間と同じ速さで進める。
// 秒数の範囲は呼ぶ側が確かめる。
func (c *Clock) Offset(seconds int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := c.now()
	cur := c.at(n)
	c.mode = ModeOffset
	c.base = cur.Add(time.Duration(seconds) * time.Second)
	c.anchor = n
}

// at は、実時間 n のときの時計の時刻を返す。
// 呼ぶ側が mu を持っていること。
func (c *Clock) at(n time.Time) time.Time {
	switch c.mode {
	case ModeFixed:
		return c.fixed
	case ModeOffset:
		return c.base.Add(n.Sub(c.anchor))
	default:
		return n
	}
}
