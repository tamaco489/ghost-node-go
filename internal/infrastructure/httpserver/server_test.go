package httpserver

import (
	"context"
	"net"
	"net/http"
	"testing"
)

var okHandler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
})

// freeAddr は、今は空いている 127.0.0.1 のアドレスを返す。
func freeAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	return addr
}

// assertFree は、addr をもう一度開けることを確かめる。開けたら閉じる。
func assertFree(t *testing.T, addr string) {
	t.Helper()
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		t.Errorf("%s is still busy: %v", addr, err)
		return
	}
	_ = ln.Close()
}

// 1 つでも開けなければ Run は error を返し、開けたほうは閉じている。
func TestRunFailsAndClosesOpenedWhenAddrIsBusy(t *testing.T) {
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = busy.Close() })
	free := freeAddr(t)

	err = Run(context.Background(),
		Server{Addr: free, Handler: okHandler},
		Server{Addr: busy.Addr().String(), Handler: okHandler},
	)
	if err == nil {
		t.Fatal("Run() error = nil, want an error")
	}
	assertFree(t, free)
}

// ctx が終わると、すべての Server を止めてから Run が返る。
func TestRunStopsAllServersOnCancel(t *testing.T) {
	first := freeAddr(t)
	second := freeAddr(t)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- Run(ctx,
			Server{Addr: first, Handler: okHandler},
			Server{Addr: second, Handler: okHandler},
		)
	}()
	cancel()

	if err := <-done; err != nil {
		t.Fatalf("Run() error = %v, want nil", err)
	}
	assertFree(t, first)
	assertFree(t, second)
}

// Limiter を渡した Server の接続は、その Limiter が数える。
func TestListenAllAppliesLimiter(t *testing.T) {
	lim := NewLimiter(1)
	ln, err := listenAll([]Server{{Addr: "127.0.0.1:0", Handler: okHandler, Limiter: lim}})
	if err != nil {
		t.Fatalf("listenAll: %v", err)
	}
	t.Cleanup(func() { _ = ln[0].Close() })

	conn := dial(t, ln[0].Addr().String())
	t.Cleanup(func() { _ = conn.Close() })

	accepted, err := ln[0].Accept()
	if err != nil {
		t.Fatalf("accept: %v", err)
	}
	t.Cleanup(func() { _ = accepted.Close() })

	want := int64(1)
	if lim.Connections().Accepted != want {
		t.Errorf("accepted = %d, want %d", lim.Connections().Accepted, want)
	}
}
