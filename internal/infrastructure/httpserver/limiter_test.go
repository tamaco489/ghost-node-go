package httpserver

import (
	"bufio"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"testing"
	"time"
)

const getRequest = "GET / HTTP/1.1\r\nHost: test\r\n\r\n"

// 上限を超えた接続は応答なしで閉じ、断った数が増える。
// 1 本閉じると、枠が返り、また接続できる。
func TestLimiterRejectsOverLimitAndRecovers(t *testing.T) {
	lim := NewLimiter(1)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	// StateClosed は、接続を閉じて枠を返したあとに届く。待ち合わせに使う。
	closed := make(chan struct{}, 1)
	srv := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = io.WriteString(w, "ok")
		}),
		ConnState: func(_ net.Conn, state http.ConnState) {
			if state == http.StateClosed {
				closed <- struct{}{}
			}
		},
	}
	go func() { _ = srv.Serve(lim.Listener(ln)) }()
	t.Cleanup(func() { _ = srv.Close() })
	addr := ln.Addr().String()

	first := dial(t, addr)
	if got := requestStatus(t, first); got != http.StatusOK {
		t.Fatalf("first status = %d, want %d", got, http.StatusOK)
	}

	second := dial(t, addr)
	// 閉じられない接続で、テストが止まらないように期限を付ける。
	if err := second.SetReadDeadline(time.Now().Add(10 * time.Second)); err != nil {
		t.Fatalf("set deadline: %v", err)
	}
	body, err := io.ReadAll(second)
	// 期限が切れたときは、接続が閉じられていない。
	if errors.Is(err, os.ErrDeadlineExceeded) {
		t.Error("rejected connection was not closed")
	}
	_ = second.Close()
	if len(body) != 0 {
		t.Errorf("rejected connection got a response: %q", body)
	}

	if got, want := lim.Connections().Rejected, int64(1); got != want {
		t.Errorf("rejected = %d, want %d", got, want)
	}
	if got, want := lim.Connections().Accepted, int64(1); got != want {
		t.Errorf("accepted = %d, want %d (rejected connections are not counted)", got, want)
	}
	if got, want := lim.Connections().Open, int64(1); got != want {
		t.Errorf("open = %d, want %d", got, want)
	}

	_ = first.Close()
	<-closed
	if got, want := lim.Connections().Open, int64(0); got != want {
		t.Errorf("open after close = %d, want %d", got, want)
	}

	third := dial(t, addr)
	t.Cleanup(func() { _ = third.Close() })
	if got := requestStatus(t, third); got != http.StatusOK {
		t.Errorf("connection after release status = %d, want %d", got, http.StatusOK)
	}
	if got, want := lim.Connections().Accepted, int64(2); got != want {
		t.Errorf("accepted after release = %d, want %d", got, want)
	}
}

func dial(t *testing.T, addr string) net.Conn {
	t.Helper()
	c, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	return c
}

// requestStatus は、c で 1 件送って応答のステータスを返す。
func requestStatus(t *testing.T, c net.Conn) int {
	t.Helper()
	if _, err := io.WriteString(c, getRequest); err != nil {
		t.Fatalf("write request: %v", err)
	}
	res, err := http.ReadResponse(bufio.NewReader(c), nil)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	defer func() { _ = res.Body.Close() }()
	_, _ = io.Copy(io.Discard, res.Body)
	return res.StatusCode
}
