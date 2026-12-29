// Package handler は、HTTP の要求の解析と応答を置く。
package handler

import "net/http"

// NewRouter は、公開するエンドポイントを登録する。
func NewRouter() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/health", health)
	return mux
}
