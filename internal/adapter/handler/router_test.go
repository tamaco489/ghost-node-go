package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// 既定の 404 と 405 は、ServeMux.Handler がパターンを空で返すことに頼る。
// その前提が Go のバージョンで変わらないことを確かめる。
func TestServeMuxPatternForDefaultResponses(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/health", health)

	tests := map[string]struct {
		method      string
		path        string
		wantPattern string
	}{
		"登録した処理があるときは、パターンを返す": {
			method:      http.MethodGet,
			path:        "/v1/health",
			wantPattern: "GET /v1/health",
		},
		"合うパスがないときは、パターンが空": {
			method:      http.MethodGet,
			path:        "/v1/unknown",
			wantPattern: "",
		},
		"パスは合うがメソッドが違うときは、パターンが空": {
			method:      http.MethodPost,
			path:        "/v1/health",
			wantPattern: "",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, pattern := mux.Handler(httptest.NewRequest(tt.method, tt.path, nil))
			if pattern != tt.wantPattern {
				t.Errorf("pattern = %q, want %q", pattern, tt.wantPattern)
			}
		})
	}
}

// メソッドを指定しない登録は、標準でないメソッドにも当たる。
// そのときも、先に 501 を返すことを確かめる。
func TestNonStandardMethodIsCheckedBeforeMux(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/any", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	rec := httptest.NewRecorder()
	newRouter(mux, nil, time.Now).ServeHTTP(rec, httptest.NewRequest("FOO", "/v1/any", nil))

	if rec.Code != http.StatusNotImplemented {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotImplemented)
	}
}

// 登録した処理が返した 404 は、本文を含めて書き換えない。
func TestRegisteredHandlerResponseIsKept(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/items", func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "item not found", http.StatusNotFound)
	})

	rec := httptest.NewRecorder()
	newRouter(mux, nil, time.Now).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/items", nil))

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	if got, want := rec.Body.String(), "item not found\n"; got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}

// `GET * HTTP/1.1` は、ServeMux が 400 を返す。
// Handler はその検査をしないので、router でも 400 のままになることを確かめる。
func TestAsteriskRequestIsBadRequest(t *testing.T) {
	rec := httptest.NewRecorder()
	newRouter(http.NewServeMux(), nil, time.Now).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "*", nil))

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}
