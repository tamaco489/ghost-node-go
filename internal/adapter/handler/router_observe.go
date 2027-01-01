package handler

import (
	"net/http"
	"strings"
	"time"
)

// statusClientClosedRequest は、応答を返し終える前に相手が切ったことを表す。
// 標準の値ではない。nginx が使う値に合わせる。
// DOC: https://github.com/nginx/nginx/blob/release-1.28.0/src/http/ngx_http_request.h
const statusClientClosedRequest = 499

// unmatched は、合うルートがないリクエストを数えるときの endpoint。
const unmatched = "unmatched"

// RequestObserver は、1 件のリクエストを数える。metrics.Registry が満たす。
type RequestObserver interface {
	ObserveRequest(method, endpoint string, status int, d time.Duration)
}

// ServeHTTP は、応答を書き、obs が nil でなければ 1 件を数える。
func (rt router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if rt.obs == nil {
		rt.serve(w, r)
		return
	}

	start := rt.now()
	sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
	endpoint := rt.serve(sw, r)
	status := sw.status
	// 応答を返し終える前に相手が切ったときは、ハンドラーの中で文脈が終わる。
	if r.Context().Err() != nil {
		status = statusClientClosedRequest
	}
	rt.obs.ObserveRequest(r.Method, endpoint, status, rt.now().Sub(start))
}

// endpointOf は、パターンからメソッドを除いたパスを返す。
// "GET /v1/health" なら "/v1/health" になる。
// パターンが空のときは unmatched を返す。
func endpointOf(pattern string) string {
	if pattern == "" {
		return unmatched
	}
	_, path, found := strings.Cut(pattern, " ")
	if !found {
		return pattern
	}
	return path
}

// statusWriter は、最初に書いたステータスを覚える。
type statusWriter struct {
	http.ResponseWriter
	status int
	wrote  bool
}

// WriteHeader は、最初のステータスを覚えてから書く。
func (s *statusWriter) WriteHeader(code int) {
	if !s.wrote {
		s.status = code
		s.wrote = true
	}
	s.ResponseWriter.WriteHeader(code)
}

// Write は、本文を書く。ステータスを書いていなければ、200 として扱う。
func (s *statusWriter) Write(p []byte) (int, error) {
	s.wrote = true
	return s.ResponseWriter.Write(p)
}
