package handler

import (
	"io"
	"net/http"
)

// health は、サーバーが応答できることを返す。ほかの部品の状態は見ない。
func health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	// 書き込みの失敗は相手が切断したときで、返せるものがない。
	_, _ = io.WriteString(w, `{"status":"ok"}`)
}
