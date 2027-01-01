package metrics

import "io"

// Exporter は、リクエストの値と、呼ぶたびに取り直す接続の値を合わせて書く。
type Exporter struct {
	reg   *Registry
	conns func() Connections
}

// NewExporter は、reg の値と conns が返す接続の値を書く Exporter を返す。
func NewExporter(reg *Registry, conns func() Connections) Exporter {
	return Exporter{reg: reg, conns: conns}
}

// WritePrometheus は、今の値を Prometheus のテキスト形式で w に書く。
func (e Exporter) WritePrometheus(w io.Writer) error {
	return e.reg.WritePrometheus(w, e.conns())
}
