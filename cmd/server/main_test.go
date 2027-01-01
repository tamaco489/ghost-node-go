package main

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// 複数の goroutine から送った件数と、requests_total の合計が一致する。
// 知らないパスは unmatched になり、送ったパスは出力に出ない。
func TestRequestsTotalMatchesSentAndHidesPaths(t *testing.T) {
	const workers = 8
	const perWorker = 50
	const secretPath = "/v1/no-such-path-xyz"

	s := newStack()
	start := make(chan struct{})
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			<-start
			for i := range perWorker {
				path := "/v1/health"
				if i%2 == 1 {
					path = secretPath
				}
				s.load.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, nil))
			}
		})
	}
	close(start)
	wg.Wait()

	out := scrape(t, s.admin)
	if strings.Contains(out, "no-such-path-xyz") {
		t.Errorf("output contains the sent path:\n%s", out)
	}
	if got, want := sumRequests(t, out), workers*perWorker; got != want {
		t.Errorf("requests_total sum = %d, want %d", got, want)
	}
	wantLines := []string{
		`ghost_node_http_requests_total{method="GET",endpoint="/v1/health",status="200"} 200`,
		`ghost_node_http_requests_total{method="GET",endpoint="unmatched",status="404"} 200`,
	}
	for _, line := range wantLines {
		if !strings.Contains(out, line+"\n") {
			t.Errorf("output lacks %q", line)
		}
	}
}

// 管理用の /metrics は 200 で、Prometheus のヘッダーを付ける。
func TestAdminMetricsResponse(t *testing.T) {
	s := newStack()
	rec := httptest.NewRecorder()
	s.admin.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	res := rec.Result()

	if res.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want %d", res.StatusCode, http.StatusOK)
	}
	if got, want := res.Header.Get("Content-Type"), "text/plain; version=0.0.4"; got != want {
		t.Errorf("Content-Type = %q, want %q", got, want)
	}
}

// 負荷用と管理用は、それぞれの上限を使う。
func TestServersUseOwnLimiter(t *testing.T) {
	s := newStack()
	got := s.servers("load", "admin")

	if len(got) != 2 {
		t.Fatalf("servers returned %d servers, want 2", len(got))
	}
	if got[0].Addr != "load" {
		t.Errorf("got[0].Addr = %q, want %q", got[0].Addr, "load")
	}
	if got[1].Addr != "admin" {
		t.Errorf("got[1].Addr = %q, want %q", got[1].Addr, "admin")
	}
	if got[0].Limiter != s.loadLimiter {
		t.Errorf("got[0].Limiter is not s.loadLimiter")
	}
	if got[1].Limiter != s.adminLimiter {
		t.Errorf("got[1].Limiter is not s.adminLimiter")
	}
}

// /metrics の接続の数は、負荷用の接続を数える。
func TestMetricsCountsLoadConnections(t *testing.T) {
	s := newStack()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = l.Close() })
	wrapped := s.loadLimiter.Listener(l)

	conn, err := net.Dial("tcp", l.Addr().String())
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	conn2, err := wrapped.Accept()
	if err != nil {
		t.Fatalf("accept: %v", err)
	}
	t.Cleanup(func() { _ = conn2.Close() })

	out := scrape(t, s.admin)
	expected := "ghost_node_http_connections_accepted_total 1\n"
	if !strings.Contains(out, expected) {
		t.Errorf("output lacks %q:\n%s", expected, out)
	}
}

// scrape は、h の /metrics の本文を返す。
func scrape(t *testing.T, h http.Handler) string {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	return rec.Body.String()
}

// sumRequests は、requests_total の全系列の値を足す。
func sumRequests(t *testing.T, out string) int {
	t.Helper()
	const prefix = "ghost_node_http_requests_total{"
	sum := 0
	for line := range strings.SplitSeq(out, "\n") {
		if !strings.HasPrefix(line, prefix) {
			continue
		}
		v, err := strconv.Atoi(line[strings.LastIndexByte(line, ' ')+1:])
		if err != nil {
			t.Fatalf("parse %q: %v", line, err)
		}
		sum += v
	}
	return sum
}
