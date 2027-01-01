package httpserver

import (
	"net"
	"sync"
	"sync/atomic"

	"github.com/tamaco489/ghost-node-go/internal/infrastructure/metrics"
)

// Limiter は、同時に開いている接続の数を上限で止める。
// 上限を超えた接続は、応答を返さずにすぐ閉じ、断った数を数える。
// 複数の goroutine から同時に使える。
type Limiter struct {
	// slots は開いている接続の数だけ要素を持つ。上限は cap で決まる。
	slots    chan struct{}
	accepted atomic.Int64
	rejected atomic.Int64
}

// NewLimiter は、maxConns 本まで開ける Limiter を返す。
func NewLimiter(maxConns int) *Limiter {
	return &Limiter{slots: make(chan struct{}, maxConns)}
}

// Connections は、今の接続の数と、受け付けた数と断った数の累計を返す。
func (l *Limiter) Connections() metrics.Connections {
	return metrics.Connections{
		Open:     int64(len(l.slots)),
		Accepted: l.accepted.Load(),
		Rejected: l.rejected.Load(),
	}
}

// Listener は、ln で受けた接続を上限で止める net.Listener を返す。
func (l *Limiter) Listener(ln net.Listener) net.Listener {
	return &limitListener{Listener: ln, lim: l}
}

// acquire は、空きがあれば枠を取って true を返す。空きがなければ false を返す。
func (l *Limiter) acquire() bool {
	select {
	case l.slots <- struct{}{}:
		return true
	default:
		return false
	}
}

// release は、取った枠を返す。acquire で取った数だけ呼ぶこと。
func (l *Limiter) release() {
	<-l.slots
}

// limitListener は、上限を超えた接続を閉じてから、次の接続を待つ。
type limitListener struct {
	net.Listener
	lim *Limiter
}

// Accept は、枠が取れた接続を返す。枠が取れない接続は閉じて、次を待つ。
func (ll *limitListener) Accept() (net.Conn, error) {
	for {
		c, err := ll.Listener.Accept()
		if err != nil {
			return nil, err
		}
		if !ll.lim.acquire() {
			ll.lim.rejected.Add(1)
			// 応答は返さない。閉じる前の読み書きもしない。
			_ = c.Close()
			continue
		}
		ll.lim.accepted.Add(1)
		return &limitConn{Conn: c, lim: ll.lim}, nil
	}
}

// limitConn は、閉じたときに枠を返す接続。
// 何度 Close されても、枠は 1 回だけ返す。
type limitConn struct {
	net.Conn
	lim  *Limiter
	once sync.Once
}

// Close は接続を閉じ、枠を返す。
func (c *limitConn) Close() error {
	err := c.Conn.Close()
	c.once.Do(c.lim.release)
	return err
}
