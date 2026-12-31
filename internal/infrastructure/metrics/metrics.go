// Package metrics は、リクエストの件数と時間、接続の数、注入した失敗を数える。
// 数えた値は Prometheus のテキスト形式で書き出す。
package metrics

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// FaultKind は、注入した失敗の種類を表す。
type FaultKind string

// 注入した失敗の種類。
const (
	FaultKindError   FaultKind = "error"
	FaultKindTimeout FaultKind = "timeout"
	FaultKindReset   FaultKind = "reset"
)

// ErrUnknownFaultKind は、FaultKind に定義のない種類を渡したときのエラー。
var ErrUnknownFaultKind = errors.New("unknown fault kind")

// ErrNegativeConnections は、接続の数に負の値を渡したときのエラー。
var ErrNegativeConnections = errors.New("negative connections")

// Connections は、書き出すときに受け取る接続の数。
// Open は現在の接続数、Accepted と Rejected は累計。
type Connections struct {
	Open     int64
	Accepted int64
	Rejected int64
}

// histogramBounds は、ヒストグラムの区切り。単位は秒で、ナノ秒の整数で持つ。
// 区切りちょうどの値は、その区切りに含める。
var histogramBounds = [...]time.Duration{
	1 * time.Millisecond,
	2 * time.Millisecond,
	5 * time.Millisecond,
	10 * time.Millisecond,
	20 * time.Millisecond,
	30 * time.Millisecond,
	50 * time.Millisecond,
	100 * time.Millisecond,
	150 * time.Millisecond,
	200 * time.Millisecond,
	300 * time.Millisecond,
	500 * time.Millisecond,
	800 * time.Millisecond,
	1 * time.Second,
	1500 * time.Millisecond,
	2 * time.Second,
	3 * time.Second,
	3500 * time.Millisecond,
	5 * time.Second,
	10 * time.Second,
}

// Registry は、数えた値を保持する。複数の goroutine から同時に使える。
type Registry struct {
	mu       sync.Mutex
	requests map[requestKey]*histogram
	faults   map[faultKey]uint64
}

type requestKey struct {
	method   string
	endpoint string
	status   string
}

type faultKey struct {
	target string
	kind   FaultKind
}

// histogram は、区切りごとの件数 (累積ではない) を持つ。
// 時間の合計は、ナノ秒の整数で持つ。
// 最後の要素は +Inf の区切りに入る件数。
type histogram struct {
	buckets []uint64
	sumNS   int64
}

// New は、空の Registry を返す。
func New() *Registry {
	return &Registry{
		requests: make(map[requestKey]*histogram),
		faults:   make(map[faultKey]uint64),
	}
}

// ObserveRequest は、1 件のリクエストを数える。
// method は GET、POST、PUT、DELETE 以外を other にまとめる。
// d が負のときは 0 として数える。
func (r *Registry) ObserveRequest(method, endpoint string, status int, d time.Duration) {
	if d < 0 {
		d = 0
	}
	key := requestKey{
		method:   normalizeMethod(method),
		endpoint: endpoint,
		status:   strconv.Itoa(status),
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	h, ok := r.requests[key]
	if !ok {
		h = &histogram{buckets: make([]uint64, len(histogramBounds)+1)}
		r.requests[key] = h
	}
	// d <= bound を満たす最初の区切りに入れる。どれにも入らなければ +Inf。
	idx := sort.Search(len(histogramBounds), func(i int) bool {
		return d <= histogramBounds[i]
	})
	h.buckets[idx]++
	h.sumNS += int64(d)
}

// CountFaultInjection は、注入した失敗を 1 件数える。
// kind が定義のない値のときは ErrUnknownFaultKind を返し、何も数えない。
func (r *Registry) CountFaultInjection(target string, kind FaultKind) error {
	switch kind {
	case FaultKindError, FaultKindTimeout, FaultKindReset:
	default:
		return fmt.Errorf("count fault injection %q: %w", kind, ErrUnknownFaultKind)
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.faults[faultKey{target: target, kind: kind}]++
	return nil
}

// WritePrometheus は、数えた値と接続の数を w に書く。
// 形式は Prometheus のテキスト形式。
// 値がまだない系列も、# HELP と # TYPE は書く。
// DOC: https://prometheus.io/docs/instrumenting/exposition_formats/
func (r *Registry) WritePrometheus(w io.Writer, conn Connections) error {
	if err := checkConnections(conn); err != nil {
		return fmt.Errorf("write metrics: %w", err)
	}

	requests, faults := r.snapshot()

	var b strings.Builder
	writeRequests(&b, requests)
	writeConnections(&b, conn)
	writeFaults(&b, faults)

	if _, err := io.WriteString(w, b.String()); err != nil {
		return fmt.Errorf("write metrics: %w", err)
	}
	return nil
}

type requestSeries struct {
	key requestKey
	h   histogram
}

type faultSeries struct {
	key   faultKey
	count uint64
}

// snapshot は、ロックの中で値をコピーし、並び替えて返す。
// 書き出しはロックの外で行う。
func (r *Registry) snapshot() ([]requestSeries, []faultSeries) {
	r.mu.Lock()
	defer r.mu.Unlock()

	requests := make([]requestSeries, 0, len(r.requests))
	for k, h := range r.requests {
		requests = append(requests, requestSeries{
			key: k,
			h: histogram{
				buckets: slices.Clone(h.buckets),
				sumNS:   h.sumNS,
			},
		})
	}
	slices.SortFunc(requests, func(a, b requestSeries) int {
		return cmp.Or(
			cmp.Compare(a.key.method, b.key.method),
			cmp.Compare(a.key.endpoint, b.key.endpoint),
			cmp.Compare(a.key.status, b.key.status),
		)
	})

	faults := make([]faultSeries, 0, len(r.faults))
	for k, n := range r.faults {
		faults = append(faults, faultSeries{key: k, count: n})
	}
	slices.SortFunc(faults, func(a, b faultSeries) int {
		return cmp.Or(
			cmp.Compare(a.key.target, b.key.target),
			cmp.Compare(a.key.kind, b.key.kind),
		)
	})

	return requests, faults
}

func writeRequests(b *strings.Builder, requests []requestSeries) {
	const counterName = "ghost_node_http_requests_total"
	const histName = "ghost_node_http_request_duration_seconds"

	writeHeader(b, counterName, "Total number of HTTP requests.", "counter")
	for _, s := range requests {
		labels := requestLabels(s.key)
		fmt.Fprintf(b, "%s%s %d\n", counterName, labels, s.h.count())
	}

	writeHeader(b, histName, "HTTP request duration in seconds.", "histogram")
	for _, s := range requests {
		labels := requestLabels(s.key)
		var cum uint64
		for i, n := range s.h.buckets {
			cum += n
			le := "+Inf"
			if i < len(histogramBounds) {
				le = formatSeconds(int64(histogramBounds[i]))
			}
			fmt.Fprintf(b, "%s_bucket%s %d\n", histName, withLE(labels, le), cum)
		}
		fmt.Fprintf(b, "%s_sum%s %s\n", histName, labels, formatSeconds(s.h.sumNS))
		fmt.Fprintf(b, "%s_count%s %d\n", histName, labels, cum)
	}
}

func writeConnections(b *strings.Builder, conn Connections) {
	writeHeader(b, "ghost_node_http_connections", "Current number of open HTTP connections.", "gauge")
	fmt.Fprintf(b, "ghost_node_http_connections %d\n", conn.Open)

	writeHeader(b, "ghost_node_http_connections_accepted_total", "Total number of accepted HTTP connections.", "counter")
	fmt.Fprintf(b, "ghost_node_http_connections_accepted_total %d\n", conn.Accepted)

	writeHeader(b, "ghost_node_http_connections_rejected_total", "Total number of rejected HTTP connections.", "counter")
	fmt.Fprintf(b, "ghost_node_http_connections_rejected_total %d\n", conn.Rejected)
}

func writeFaults(b *strings.Builder, faults []faultSeries) {
	const name = "ghost_node_fault_injections_total"

	writeHeader(b, name, "Total number of injected faults.", "counter")
	for _, s := range faults {
		labels := labelSet(
			labelPair{"target", s.key.target},
			labelPair{"kind", string(s.key.kind)},
		)
		fmt.Fprintf(b, "%s%s %d\n", name, labels, s.count)
	}
}

func writeHeader(b *strings.Builder, name, help, typ string) {
	fmt.Fprintf(b, "# HELP %s %s\n", name, help)
	fmt.Fprintf(b, "# TYPE %s %s\n", name, typ)
}

// count は、区切りの件数の合計を返す。requests_total と _count の値になる。
func (h histogram) count() uint64 {
	var n uint64
	for _, c := range h.buckets {
		n += c
	}
	return n
}

// normalizeMethod は、集計する method 以外を other にまとめる。
func normalizeMethod(method string) string {
	switch method {
	case "GET", "POST", "PUT", "DELETE":
		return method
	default:
		return "other"
	}
}

func checkConnections(conn Connections) error {
	for _, v := range []int64{conn.Open, conn.Accepted, conn.Rejected} {
		if v < 0 {
			return fmt.Errorf("%w: %d", ErrNegativeConnections, v)
		}
	}
	return nil
}

type labelPair struct {
	name  string
	value string
}

// labelSet は、{name="value",...} の形の文字列を作る。
// 値は Prometheus の規則でエスケープする。
func labelSet(pairs ...labelPair) string {
	var b strings.Builder
	b.WriteString("{")
	for i, p := range pairs {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(p.name)
		b.WriteString(`="`)
		b.WriteString(labelEscaper.Replace(p.value))
		b.WriteString(`"`)
	}
	b.WriteString("}")
	return b.String()
}

// labelEscaper は、ラベルの値の \、"、改行をエスケープする。
var labelEscaper = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`)

func requestLabels(k requestKey) string {
	return labelSet(
		labelPair{"method", k.method},
		labelPair{"endpoint", k.endpoint},
		labelPair{"status", k.status},
	)
}

// withLE は、{...} の中に le を足す。le は一番後ろに置く。
func withLE(labels, le string) string {
	return strings.TrimSuffix(labels, "}") + `,le="` + le + `"}`
}

// formatSeconds は、ナノ秒を秒の 10 進数の文字列にする。浮動小数は通さない。
// 例: 1000000 は "0.001"、1000000000 は "1"。
func formatSeconds(ns int64) string {
	const sec = int64(time.Second)
	whole, frac := ns/sec, ns%sec
	if frac == 0 {
		return strconv.FormatInt(whole, 10)
	}
	return strings.TrimRight(fmt.Sprintf("%d.%09d", whole, frac), "0")
}
