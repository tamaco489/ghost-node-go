// Package random は、シードで結果が決まる乱数を返す。
package random

import (
	"hash/fnv"
	"math/rand/v2"
	"sync"
)

// DefaultSeed は、シードを指定しないときに使う値。
const DefaultSeed uint64 = 42

// Streams は、名前ごとに別の乱数の列を持つ。
// 複数の goroutine から同時に使える。
type Streams struct {
	mu      sync.Mutex
	seed    uint64
	streams map[string]*rand.Rand
}

// New は、seed で始まる Streams を返す。
func New(seed uint64) *Streams {
	return &Streams{
		seed:    seed,
		streams: make(map[string]*rand.Rand),
	}
}

// stream は、name の列を返す。初めて引く名前なら、列を作る。
// s.mu をロックしてから呼ぶこと。
func (s *Streams) stream(name string) *rand.Rand {
	if r, ok := s.streams[name]; ok {
		return r
	}
	h := fnv.New64a()
	h.Write([]byte(name))
	k := h.Sum64()
	r := rand.New(rand.NewPCG(s.seed, k))
	s.streams[name] = r
	return r
}

// Int64 は、lowest から highest までの整数を、両端を含めて偏りなく返す。
// lowest ≦ highest と、幅が int64 に入ることは、呼ぶ側が守る。
func (s *Streams) Int64(name string, lowest, highest int64) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return lowest + int64(s.stream(name).Uint64N(uint64(highest-lowest)+1))
}

// Float64 は 0 以上 1 未満の小数を返す。
func (s *Streams) Float64(name string) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stream(name).Float64()
}

// Hit は、rate (0 から 1) の割合で true を返す。
// rate が 0 や 1 でも、必ず 1 回引く。
func (s *Streams) Hit(name string, rate float64) bool {
	return s.Float64(name) < rate
}

// Reset は、すべての列を、新しいシードの初めからにする。
func (s *Streams) Reset(seed uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seed = seed
	clear(s.streams)
}

// Seed は今のシードを返す。どの列も進めない。
func (s *Streams) Seed() uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.seed
}
