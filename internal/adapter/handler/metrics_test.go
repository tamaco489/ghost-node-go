package handler

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// fakeMetrics は、決まった本文を書く。fail が true のときは書けずに失敗する。
type fakeMetrics struct {
	fail bool
}

func (f fakeMetrics) WritePrometheus(w io.Writer) error {
	if f.fail {
		return errors.New("boom")
	}
	_, err := io.WriteString(w, "ghost_node_http_connections 1\n")
	return err
}

func TestAdminRouter(t *testing.T) {
	tests := map[string]struct {
		metrics    Metrics
		method     string
		path       string
		wantStatus int
		wantCT     string
		wantAllow  string
		wantBody   string
	}{
		"GET /metrics は Prometheus の形式で 200 を返す": {
			metrics:    fakeMetrics{},
			method:     http.MethodGet,
			path:       "/metrics",
			wantStatus: http.StatusOK,
			wantCT:     "text/plain; version=0.0.4",
			wantBody:   "ghost_node_http_connections 1\n",
		},
		"POST /metrics は 405 を返す": {
			metrics:    fakeMetrics{},
			method:     http.MethodPost,
			path:       "/metrics",
			wantStatus: http.StatusMethodNotAllowed,
			wantCT:     "application/json",
			wantAllow:  "GET, HEAD",
			wantBody:   `{"error":{"code":"method_not_allowed","message":"method not allowed"}}`,
		},
		"管理用では /v1/health が 404 になる": {
			metrics:    fakeMetrics{},
			method:     http.MethodGet,
			path:       "/v1/health",
			wantStatus: http.StatusNotFound,
			wantCT:     "application/json",
			wantBody:   `{"error":{"code":"route_not_found","message":"route not found"}}`,
		},
		"標準でないメソッドは 501 を返す": {
			metrics:    fakeMetrics{},
			method:     "FOO",
			path:       "/metrics",
			wantStatus: http.StatusNotImplemented,
			wantCT:     "application/json",
			wantBody:   `{"error":{"code":"method_not_implemented","message":"method not implemented"}}`,
		},
		"書けなかったときは 500 を返し、本文に内部の文章を出さない": {
			metrics:    fakeMetrics{fail: true},
			method:     http.MethodGet,
			path:       "/metrics",
			wantStatus: http.StatusInternalServerError,
			wantCT:     "application/json",
			wantBody:   `{"error":{"code":"internal_error","message":"internal server error"}}`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			NewAdminRouter(tt.metrics).ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))
			res := rec.Result()

			if res.StatusCode != tt.wantStatus {
				t.Errorf("status = %d, want %d", res.StatusCode, tt.wantStatus)
			}
			if got := res.Header.Get("Content-Type"); got != tt.wantCT {
				t.Errorf("Content-Type = %q, want %q", got, tt.wantCT)
			}
			if tt.wantAllow != "" && res.Header.Get("Allow") != tt.wantAllow {
				t.Errorf("Allow = %q, want %q", res.Header.Get("Allow"), tt.wantAllow)
			}
			if got := rec.Body.String(); got != tt.wantBody {
				t.Errorf("body = %q, want %q", got, tt.wantBody)
			}
		})
	}
}

// 負荷用と管理用のルートは分かれている。
func TestLoadAndAdminRoutesAreSeparate(t *testing.T) {
	rec := httptest.NewRecorder()
	NewRouter(nil).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("load GET /metrics status = %d, want %d", rec.Code, http.StatusNotFound)
	}

	rec = httptest.NewRecorder()
	NewAdminRouter(fakeMetrics{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/health", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("admin GET /v1/health status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}
