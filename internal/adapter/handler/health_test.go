package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealth(t *testing.T) {
	tests := map[string]struct {
		method     string
		path       string
		wantStatus int
		wantCT     string
		wantAllow  string
		wantBody   string
	}{
		"GET は ok を返す": {
			method:     http.MethodGet,
			path:       "/v1/health",
			wantStatus: http.StatusOK,
			wantCT:     "application/json",
			wantBody:   `{"status":"ok"}`,
		},
		"POST は受け付けない": {
			method:     http.MethodPost,
			path:       "/v1/health",
			wantStatus: http.StatusMethodNotAllowed,
			wantCT:     "application/json",
			wantAllow:  "GET, HEAD",
			wantBody:   `{"error":{"code":"method_not_allowed","message":"method not allowed"}}`,
		},
		"登録していないパスは 404 を返す": {
			method:     http.MethodGet,
			path:       "/v1/unknown",
			wantStatus: http.StatusNotFound,
			wantCT:     "application/json",
			wantBody:   `{"error":{"code":"route_not_found","message":"route not found"}}`,
		},
		"登録していないパスへの POST は 405 ではなく 404 を返す": {
			method:     http.MethodPost,
			path:       "/v1/unknown",
			wantStatus: http.StatusNotFound,
			wantCT:     "application/json",
			wantBody:   `{"error":{"code":"route_not_found","message":"route not found"}}`,
		},
		"標準でないメソッドは 501 を返す": {
			method:     "FOO",
			path:       "/v1/unknown",
			wantStatus: http.StatusNotImplemented,
			wantCT:     "application/json",
			wantBody:   `{"error":{"code":"method_not_implemented","message":"method not implemented"}}`,
		},
		"標準でないメソッドは、パスが合っても 501 を返す": {
			method:     "FOO",
			path:       "/v1/health",
			wantStatus: http.StatusNotImplemented,
			wantCT:     "application/json",
			wantBody:   `{"error":{"code":"method_not_implemented","message":"method not implemented"}}`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			NewRouter(nil).ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))
			res := rec.Result()

			if res.StatusCode != tt.wantStatus {
				t.Errorf("status = %d, want %d", res.StatusCode, tt.wantStatus)
			}
			if tt.wantCT != "" && res.Header.Get("Content-Type") != tt.wantCT {
				t.Errorf("Content-Type = %q, want %q", res.Header.Get("Content-Type"), tt.wantCT)
			}
			if tt.wantAllow != "" && res.Header.Get("Allow") != tt.wantAllow {
				t.Errorf("Allow = %q, want %q", res.Header.Get("Allow"), tt.wantAllow)
			}
			if tt.wantBody != "" {
				if got := rec.Body.String(); got != tt.wantBody {
					t.Errorf("body = %q, want %q", got, tt.wantBody)
				}
			}
		})
	}
}
