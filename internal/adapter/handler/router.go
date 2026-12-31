// Package handler は、HTTP の要求の解析と応答を置く。
package handler

import (
	"bytes"
	"log/slog"
	"maps"
	"net/http"
)

// standardMethods は、標準の HTTP のメソッドの一覧。
// ここにないメソッドは 501 を返す。
// DOC: https://www.rfc-editor.org/rfc/rfc9110.html#name-methods
var standardMethods = map[string]bool{
	http.MethodGet:     true,
	http.MethodHead:    true,
	http.MethodPost:    true,
	http.MethodPut:     true,
	http.MethodPatch:   true,
	http.MethodDelete:  true,
	http.MethodConnect: true,
	http.MethodOptions: true,
	http.MethodTrace:   true,
}

// NewRouter は、公開するエンドポイントを登録する。
func NewRouter() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/health", health)
	return newRouter(mux)
}

// router は、ServeMux の既定の 404 と 405 を、
// エラーの形の応答に置き換える。
// 登録した処理の応答は、そのまま返す。
type router struct {
	mux *http.ServeMux
}

// newRouter は、mux の前に置いて、既定の応答をエラーの形にする。
func newRouter(mux *http.ServeMux) http.Handler {
	return router{mux: mux}
}

// ServeHTTP は、標準でないメソッドを 501 にし、そのほかは mux に任せる。
func (rt router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !standardMethods[r.Method] {
		writeErrorOrLog(w, newMethodNotImplementedError())
		return
	}
	h, pattern := rt.mux.Handler(r)
	// 登録した処理があるときは、パターンが空にならない。
	// 空のときは既定の 404 か 405 か、パスを整えるリダイレクトになる。
	// RequestURI が * のときは、ServeMux が 400 を返す。
	// Handler はその検査をしないので、mux に任せる。
	if pattern != "" || r.RequestURI == "*" {
		rt.mux.ServeHTTP(w, r)
		return
	}
	rec := newDefaultRecorder()
	h.ServeHTTP(rec, r)
	switch rec.status {
	case http.StatusNotFound:
		writeErrorOrLog(w, newRouteNotFoundError())
	case http.StatusMethodNotAllowed:
		w.Header().Set("Allow", rec.header.Get("Allow"))
		writeErrorOrLog(w, newMethodNotAllowedError())
	default:
		// リダイレクトなどは、ServeMux の応答をそのまま返す。
		rec.replay(w)
	}
}

// writeErrorOrLog は、エラーの応答を書く。書けなかったときは、ログに残す。
func writeErrorOrLog(w http.ResponseWriter, e apiError) {
	if err := writeError(w, e); err != nil {
		slog.Error("write error response", "error", err)
	}
}

// defaultRecorder は、ServeMux の既定の応答を溜める。
// 送らずに保ち、ステータスを見てから、必要なら replay で送る。
type defaultRecorder struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func newDefaultRecorder() *defaultRecorder {
	return &defaultRecorder{header: http.Header{}, status: http.StatusOK}
}

func (d *defaultRecorder) Header() http.Header {
	return d.header
}

func (d *defaultRecorder) WriteHeader(code int) {
	d.status = code
}

func (d *defaultRecorder) Write(p []byte) (int, error) {
	return d.body.Write(p)
}

// replay は、溜めた応答を w に送る。
func (d *defaultRecorder) replay(w http.ResponseWriter) {
	maps.Copy(w.Header(), d.header)
	w.WriteHeader(d.status)
	// 書き込みの失敗は相手が切断したときで、返せるものがない。
	_, _ = w.Write(d.body.Bytes())
}
