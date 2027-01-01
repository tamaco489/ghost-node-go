package handler

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
)

// metricsContentType は、Prometheus のテキスト形式のバージョン 0.0.4 を表す。
// DOC: https://prometheus.io/docs/instrumenting/exposition_formats/
const metricsContentType = "text/plain; version=0.0.4"

// Metrics は、Prometheus のテキスト形式で値を書く。
type Metrics interface {
	WritePrometheus(w io.Writer) error
}

// serveMetrics は、m の値を GET /metrics の応答として返す。
// 書けなかったときは、本文を送らずに 500 を返す。
func serveMetrics(m Metrics) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		// 途中まで書いた本文を送らないように、先に全部溜める。
		var buf bytes.Buffer
		if err := m.WritePrometheus(&buf); err != nil {
			slog.Error("write metrics")
			writeErrorOrLog(w, newInternalError())
			return
		}
		w.Header().Set("Content-Type", metricsContentType)
		// 書き込みの失敗は相手が切断したときで、返せるものがない。
		_, _ = w.Write(buf.Bytes())
	}
}
