package random_test

import (
	"math"
	"math/rand/v2"
	"slices"
	"sync"
	"testing"

	"github.com/tamaco489/ghost-node-go/internal/infrastructure/random"
)

func draw(s *random.Streams, name string, n int) []int64 {
	var out []int64
	for range n {
		out = append(out, s.Int64(name, 0, 999999))
	}
	return out
}

func TestSameSeedSameSequence(t *testing.T) {
	s1 := random.New(1)
	s2 := random.New(1)
	got := draw(s1, "a", 10)
	want := draw(s2, "a", 10)
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestDifferentSeedOrName(t *testing.T) {
	s1 := random.New(1)
	a1 := draw(s1, "a", 10)

	s2 := random.New(2)
	a2 := draw(s2, "a", 10)

	s3 := random.New(1)
	b := draw(s3, "b", 10)

	if slices.Equal(a1, a2) {
		t.Errorf("same seed %v and different seed %v produced equal results", a1, a2)
	}
	if slices.Equal(a1, b) {
		t.Errorf("different names produced equal results: %v", a1)
	}
}

func TestOtherStreamDoesNotAffect(t *testing.T) {
	want := draw(random.New(1), "a", 10)

	s := random.New(1)
	got := draw(s, "a", 5)
	draw(s, "b", 100)
	got = append(got, draw(s, "a", 5)...)

	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestResetRestartsAllStreams(t *testing.T) {
	s := random.New(1)
	a := draw(s, "a", 10)
	b := draw(s, "b", 10)

	s.Reset(1)
	a2 := draw(s, "a", 10)
	b2 := draw(s, "b", 10)

	if !slices.Equal(a, a2) {
		t.Errorf("a after reset: got %v, want %v", a2, a)
	}
	if !slices.Equal(b, b2) {
		t.Errorf("b after reset: got %v, want %v", b2, b)
	}

	s.Reset(2)
	a4 := draw(s, "a", 10)
	s3 := random.New(2)
	a3 := draw(s3, "a", 10)

	if !slices.Equal(a4, a3) {
		t.Errorf("after Reset(2): got %v, want %v", a4, a3)
	}
	if s.Seed() != 2 {
		t.Errorf("Seed() = %d, want 2", s.Seed())
	}
}

func TestSeedDoesNotAdvance(t *testing.T) {
	s := random.New(random.DefaultSeed)
	if s.Seed() != 42 {
		t.Errorf("Seed() = %d, want 42", s.Seed())
	}

	var got []int64
	for range 5 {
		got = append(got, s.Int64("a", 0, 999999))
	}
	_ = s.Seed()
	for range 5 {
		got = append(got, s.Int64("a", 0, 999999))
	}

	want := draw(random.New(random.DefaultSeed), "a", 10)
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestInt64Range(t *testing.T) {
	s := random.New(1)
	if got := s.Int64("a", 7, 7); got != 7 {
		t.Errorf("Int64(\"a\", 7, 7) = %d, want 7", got)
	}

	counts := make(map[int64]bool)
	for range 1000 {
		v := s.Int64("a", 0, 2)
		if v < 0 || v > 2 {
			t.Errorf("Int64(\"a\", 0, 2) = %d out of range", v)
		}
		counts[v] = true
	}
	for i := int64(0); i <= 2; i++ {
		if !counts[i] {
			t.Errorf("value %d never appeared", i)
		}
	}

	got := s.Int64("a", 0, math.MaxInt64)
	if got < 0 {
		t.Errorf("Int64(\"a\", 0, MaxInt64) = %d, want >= 0", got)
	}
}

func TestHitRate(t *testing.T) {
	s := random.New(1)
	for range 1000 {
		if s.Hit("a", 0) {
			t.Error("Hit(\"a\", 0) returned true")
		}
	}

	for range 1000 {
		if !s.Hit("a", 1) {
			t.Error("Hit(\"a\", 1) returned false")
		}
	}

	s1 := random.New(1)
	_ = s1.Hit("a", 0)
	f1 := s1.Float64("a")

	s2 := random.New(1)
	_ = s2.Hit("a", 0.5)
	f2 := s2.Float64("a")

	s3 := random.New(1)
	_ = s3.Hit("a", 1)
	f3 := s3.Float64("a")

	if f1 != f2 {
		t.Errorf("Float64 after Hit 0: got %v, want %v", f1, f2)
	}
	if f2 != f3 {
		t.Errorf("Float64 after Hit 0.5: got %v, want %v", f2, f3)
	}
}

// 率は、同じ列の Float64 と比べた結果になる。
func TestHitMatchesFloat64(t *testing.T) {
	hits := random.New(1)
	floats := random.New(1)
	for range 1000 {
		got := hits.Hit("a", 0.3)
		v := floats.Float64("a")
		if want := v < 0.3; got != want {
			t.Fatalf("Hit(0.3) = %t, want %t (Float64 = %v)", got, want, v)
		}
		if v < 0 || v >= 1 {
			t.Fatalf("Float64() = %v, want 0 or more and less than 1", v)
		}
	}
}

// 列の種は、シードと、名前の FNV-1a の 64 ビットの値の 2 つになる。
func TestStreamSeed(t *testing.T) {
	const fnv1aOfA = 0xaf63dc4c8601ec8c
	want := rand.New(rand.NewPCG(42, fnv1aOfA)).Float64()
	if got := random.New(42).Float64("a"); got != want {
		t.Errorf("Float64(\"a\") = %v, want %v", got, want)
	}
}

// 同時に引いても、値が抜けたり重なったりしない。
func TestConcurrentDrawsMatchSequential(t *testing.T) {
	const workers = 8
	const perWorker = 100

	s := random.New(1)
	start := make(chan struct{})
	results := make([][]int64, workers)
	var wg sync.WaitGroup
	for i := range workers {
		wg.Go(func() {
			<-start
			results[i] = draw(s, "a", perWorker)
		})
	}
	close(start)
	wg.Wait()

	got := slices.Concat(results...)
	slices.Sort(got)
	want := draw(random.New(1), "a", workers*perWorker)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("concurrent draws differ from sequential draws: got %d values, want %d", len(got), len(want))
	}
}

// 引くこととシードの入れ直しを、同時に行える。
func TestConcurrentUseWithReset(t *testing.T) {
	s := random.New(1)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			<-start
			for range 100 {
				s.Int64("a", 0, 9)
				s.Hit("b", 0.5)
				s.Reset(1)
				s.Seed()
			}
		})
	}
	close(start)
	wg.Wait()

	s.Reset(1)
	got := draw(s, "a", 10)
	want := draw(random.New(1), "a", 10)
	if !slices.Equal(got, want) {
		t.Errorf("after concurrent use and Reset(1): got %v, want %v", got, want)
	}
}
