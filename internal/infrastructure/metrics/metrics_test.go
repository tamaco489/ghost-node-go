package metrics

import (
	"bytes"
	"errors"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func render(t *testing.T, r *Registry, conn Connections) string {
	t.Helper()
	var buf bytes.Buffer
	if err := r.WritePrometheus(&buf, conn); err != nil {
		t.Fatalf("WritePrometheus() error = %v", err)
	}
	return buf.String()
}

// hasLine は、出力の中に、その行 (完全一致) があるかを返す。
func hasLine(out, line string) bool {
	for l := range strings.SplitSeq(out, "\n") {
		if l == line {
			return true
		}
	}
	return false
}

const healthLabels = `{method="GET",endpoint="/v1/health",status="200"`

func TestObserveBoundary(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		d        time.Duration
		wantLine string
	}{
		"1 ミリ秒ちょうどは le=0.001 に入る": {
			d:        time.Millisecond,
			wantLine: `ghost_node_http_request_duration_seconds_bucket` + healthLabels + `,le="0.001"} 1`,
		},
		"10 秒ちょうどは le=10 に入る": {
			d:        10 * time.Second,
			wantLine: `ghost_node_http_request_duration_seconds_bucket` + healthLabels + `,le="10"} 1`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := New()
			r.ObserveRequest("GET", "/v1/health", 200, tt.d)
			out := render(t, r, Connections{})
			if !hasLine(out, tt.wantLine) {
				t.Errorf("出力に %q がない\n%s", tt.wantLine, out)
			}
		})
	}
}

func TestObserveOverTenSecondsOnlyInInf(t *testing.T) {
	t.Parallel()

	r := New()
	r.ObserveRequest("GET", "/v1/health", 200, 10*time.Second+time.Nanosecond)
	out := render(t, r, Connections{})

	if !hasLine(out, `ghost_node_http_request_duration_seconds_bucket`+healthLabels+`,le="10"} 0`) {
		t.Errorf("le=10 に入っている\n%s", out)
	}
	if !hasLine(out, `ghost_node_http_request_duration_seconds_bucket`+healthLabels+`,le="+Inf"} 1`) {
		t.Errorf("+Inf に入っていない\n%s", out)
	}
	if !hasLine(out, `ghost_node_http_request_duration_seconds_count`+healthLabels+`} 1`) {
		t.Errorf("_count が 1 でない\n%s", out)
	}
}

func TestRequestsCountMatchesHistogram(t *testing.T) {
	t.Parallel()

	r := New()
	durations := []time.Duration{
		500 * time.Microsecond,
		20 * time.Millisecond,
		3 * time.Second,
		11 * time.Second,
		time.Millisecond,
		150 * time.Millisecond,
		0,
	}
	for _, d := range durations {
		r.ObserveRequest("GET", "/v1/health", 200, d)
	}
	out := render(t, r, Connections{})

	want := []string{
		`ghost_node_http_requests_total` + healthLabels + `} 7`,
		`ghost_node_http_request_duration_seconds_count` + healthLabels + `} 7`,
		`ghost_node_http_request_duration_seconds_bucket` + healthLabels + `,le="+Inf"} 7`,
	}
	for _, line := range want {
		if !hasLine(out, line) {
			t.Errorf("出力に %q がない\n%s", line, out)
		}
	}
}

func TestSumIsExactNanoseconds(t *testing.T) {
	t.Parallel()

	r := New()
	for range 10 {
		r.ObserveRequest("GET", "/v1/health", 200, 100*time.Millisecond)
	}
	out := render(t, r, Connections{})

	if !hasLine(out, `ghost_node_http_request_duration_seconds_sum`+healthLabels+`} 1`) {
		t.Errorf("_sum が 1 でない\n%s", out)
	}
}

func TestOrderDoesNotChangeOutput(t *testing.T) {
	t.Parallel()

	type obs struct {
		method, endpoint string
		status           int
		d                time.Duration
	}
	items := []obs{
		{"GET", "/v1/health", 200, 3 * time.Millisecond},
		{"POST", "/v1/health", 405, 40 * time.Millisecond},
		{"GET", "/v1/other", 404, 2 * time.Second},
		{"PUT", "/v1/health", 200, 0},
		{"GET", "/v1/health", 200, 12 * time.Second},
	}

	type fault struct {
		target string
		kind   FaultKind
	}
	faults := []fault{
		{"/v1/health", FaultKindError},
		{"/v1/health", FaultKindTimeout},
		{"/v1/other", FaultKindReset},
		{"/v1/other", FaultKindError},
		{"/v1/other", FaultKindError},
		{"a", FaultKindTimeout},
	}

	forward := New()
	for _, o := range items {
		forward.ObserveRequest(o.method, o.endpoint, o.status, o.d)
	}
	for _, f := range faults {
		if err := forward.CountFaultInjection(f.target, f.kind); err != nil {
			t.Fatalf("CountFaultInjection(%q, %q) error = %v", f.target, f.kind, err)
		}
	}
	backward := New()
	for _, o := range slices.Backward(items) {
		backward.ObserveRequest(o.method, o.endpoint, o.status, o.d)
	}
	for _, f := range slices.Backward(faults) {
		if err := backward.CountFaultInjection(f.target, f.kind); err != nil {
			t.Fatalf("CountFaultInjection(%q, %q) error = %v", f.target, f.kind, err)
		}
	}

	conn := Connections{Open: 1, Accepted: 2, Rejected: 3}
	a, b := render(t, forward, conn), render(t, backward, conn)
	if a != b {
		t.Errorf("順番を変えると出力が変わる\n--- forward\n%s\n--- backward\n%s", a, b)
	}

	// 順番を変えても、系列は決まった順に並ぶ。
	wantRequests := []string{
		`ghost_node_http_requests_total{method="GET",endpoint="/v1/health",status="200"} 2`,
		`ghost_node_http_requests_total{method="GET",endpoint="/v1/other",status="404"} 1`,
		`ghost_node_http_requests_total{method="POST",endpoint="/v1/health",status="405"} 1`,
		`ghost_node_http_requests_total{method="PUT",endpoint="/v1/health",status="200"} 1`,
	}
	wantFaults := []string{
		`ghost_node_fault_injections_total{target="/v1/health",kind="error"} 1`,
		`ghost_node_fault_injections_total{target="/v1/health",kind="timeout"} 1`,
		`ghost_node_fault_injections_total{target="/v1/other",kind="error"} 2`,
		`ghost_node_fault_injections_total{target="/v1/other",kind="reset"} 1`,
		`ghost_node_fault_injections_total{target="a",kind="timeout"} 1`,
	}
	if got := linesWithPrefix(a, "ghost_node_http_requests_total{"); !slices.Equal(got, wantRequests) {
		t.Errorf("requests_total の順が違う\ngot  %q\nwant %q", got, wantRequests)
	}
	if got := linesWithPrefix(a, "ghost_node_fault_injections_total{"); !slices.Equal(got, wantFaults) {
		t.Errorf("fault_injections_total の順が違う\ngot  %q\nwant %q", got, wantFaults)
	}
}

// linesWithPrefix は、出力の中で prefix で始まる行を、出た順に返す。
func linesWithPrefix(out, prefix string) []string {
	var got []string
	for l := range strings.SplitSeq(out, "\n") {
		if strings.HasPrefix(l, prefix) {
			got = append(got, l)
		}
	}
	return got
}

func TestMethodOtherAndLabelEscape(t *testing.T) {
	t.Parallel()

	r := New()
	r.ObserveRequest("PATCH", `/v1/"x"`, 200, time.Millisecond)
	out := render(t, r, Connections{})

	want := `ghost_node_http_requests_total{method="other",endpoint="/v1/\"x\"",status="200"} 1`
	if !hasLine(out, want) {
		t.Errorf("出力に %q がない\n%s", want, out)
	}
}

func TestEscapeBackslashAndNewline(t *testing.T) {
	t.Parallel()

	r := New()
	if err := r.CountFaultInjection("a\\b\nc", FaultKindReset); err != nil {
		t.Fatalf("CountFaultInjection() error = %v", err)
	}
	out := render(t, r, Connections{})

	want := `ghost_node_fault_injections_total{target="a\\b\nc",kind="reset"} 1`
	if !hasLine(out, want) {
		t.Errorf("出力に %q がない\n%s", want, out)
	}
}

func TestUnknownFaultKind(t *testing.T) {
	t.Parallel()

	r := New()
	err := r.CountFaultInjection("/v1/health", FaultKind("panic"))
	if !errors.Is(err, ErrUnknownFaultKind) {
		t.Fatalf("error = %v, want ErrUnknownFaultKind", err)
	}
	out := render(t, r, Connections{})
	if strings.Contains(out, "ghost_node_fault_injections_total{") {
		t.Errorf("未知の種類が数えられている\n%s", out)
	}
}

func TestEmptyRegistryWritesHeaders(t *testing.T) {
	t.Parallel()

	out := render(t, New(), Connections{Open: 4, Accepted: 5, Rejected: 6})

	for _, want := range []string{
		"# HELP ghost_node_http_requests_total ",
		"# TYPE ghost_node_http_requests_total counter",
		"# TYPE ghost_node_http_request_duration_seconds histogram",
		"# TYPE ghost_node_fault_injections_total counter",
		"ghost_node_http_connections 4",
		"ghost_node_http_connections_accepted_total 5",
		"ghost_node_http_connections_rejected_total 6",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("出力に %q がない\n%s", want, out)
		}
	}
}

func TestNegativeConnectionsRejected(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		conn Connections
	}{
		"開いている接続が負": {conn: Connections{Open: -1}},
		"受け付けた接続が負": {conn: Connections{Accepted: -1}},
		"拒否した接続が負":  {conn: Connections{Rejected: -1}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var buf bytes.Buffer
			err := New().WritePrometheus(&buf, tt.conn)
			if !errors.Is(err, ErrNegativeConnections) {
				t.Fatalf("error = %v, want ErrNegativeConnections", err)
			}
			if buf.Len() != 0 {
				t.Errorf("エラーのとき出力が書かれた: %q", buf.String())
			}
		})
	}
}

// boomWriter は、書けないことを表す Writer。
type boomWriter struct{ err error }

func (w boomWriter) Write([]byte) (int, error) { return 0, w.err }

func TestWriteErrorIsReturned(t *testing.T) {
	t.Parallel()

	boom := errors.New("boom")
	err := New().WritePrometheus(boomWriter{err: boom}, Connections{})
	if !errors.Is(err, boom) {
		t.Fatalf("error = %v, want wrapping boom", err)
	}
}

func TestDeleteIsKeptAsItsMethod(t *testing.T) {
	t.Parallel()

	r := New()
	r.ObserveRequest("DELETE", "/v1/health", 204, 0)
	out := render(t, r, Connections{})

	want := `ghost_node_http_requests_total{method="DELETE",endpoint="/v1/health",status="204"} 1`
	if !hasLine(out, want) {
		t.Errorf("出力に %q がない\n%s", want, out)
	}
}

func TestNegativeDurationCountsAsZero(t *testing.T) {
	t.Parallel()

	r := New()
	r.ObserveRequest("GET", "/v1/health", 200, -5*time.Millisecond)
	out := render(t, r, Connections{})

	if !hasLine(out, `ghost_node_http_request_duration_seconds_bucket`+healthLabels+`,le="0.001"} 1`) {
		t.Errorf("負の時間が最初の区切りに入っていない\n%s", out)
	}
	if !hasLine(out, `ghost_node_http_request_duration_seconds_sum`+healthLabels+`} 0`) {
		t.Errorf("負の時間が 0 として数えられていない\n%s", out)
	}
}

// bucketLine は、/v1/health の 1 つの区切りの行を作る。
func bucketLine(le, n string) string {
	return `ghost_node_http_request_duration_seconds_bucket` + healthLabels + `,le="` + le + `"} ` + n
}

func TestFullOutput(t *testing.T) {
	t.Parallel()

	r := New()
	r.ObserveRequest("GET", "/v1/health", 200, 3*time.Millisecond)
	if err := r.CountFaultInjection("/v1/health", FaultKindTimeout); err != nil {
		t.Fatalf("CountFaultInjection() error = %v", err)
	}
	out := render(t, r, Connections{Open: 1, Accepted: 2, Rejected: 3})

	// 3ms は le=0.005 から入り、それ以上の区切りはすべて 1 になる。
	want := strings.Join([]string{
		`# HELP ghost_node_http_requests_total Total number of HTTP requests.`,
		`# TYPE ghost_node_http_requests_total counter`,
		`ghost_node_http_requests_total` + healthLabels + `} 1`,
		`# HELP ghost_node_http_request_duration_seconds HTTP request duration in seconds.`,
		`# TYPE ghost_node_http_request_duration_seconds histogram`,
		bucketLine("0.001", "0"),
		bucketLine("0.002", "0"),
		bucketLine("0.005", "1"),
		bucketLine("0.01", "1"),
		bucketLine("0.02", "1"),
		bucketLine("0.03", "1"),
		bucketLine("0.05", "1"),
		bucketLine("0.1", "1"),
		bucketLine("0.15", "1"),
		bucketLine("0.2", "1"),
		bucketLine("0.3", "1"),
		bucketLine("0.5", "1"),
		bucketLine("0.8", "1"),
		bucketLine("1", "1"),
		bucketLine("1.5", "1"),
		bucketLine("2", "1"),
		bucketLine("3", "1"),
		bucketLine("3.5", "1"),
		bucketLine("5", "1"),
		bucketLine("10", "1"),
		bucketLine("+Inf", "1"),
		`ghost_node_http_request_duration_seconds_sum` + healthLabels + `} 0.003`,
		`ghost_node_http_request_duration_seconds_count` + healthLabels + `} 1`,
		`# HELP ghost_node_http_connections Current number of open HTTP connections.`,
		`# TYPE ghost_node_http_connections gauge`,
		`ghost_node_http_connections 1`,
		`# HELP ghost_node_http_connections_accepted_total Total number of accepted HTTP connections.`,
		`# TYPE ghost_node_http_connections_accepted_total counter`,
		`ghost_node_http_connections_accepted_total 2`,
		`# HELP ghost_node_http_connections_rejected_total Total number of rejected HTTP connections.`,
		`# TYPE ghost_node_http_connections_rejected_total counter`,
		`ghost_node_http_connections_rejected_total 3`,
		`# HELP ghost_node_fault_injections_total Total number of injected faults.`,
		`# TYPE ghost_node_fault_injections_total counter`,
		`ghost_node_fault_injections_total{target="/v1/health",kind="timeout"} 1`,
	}, "\n") + "\n"

	if out != want {
		t.Errorf("出力が違う\n--- got\n%s\n--- want\n%s", out, want)
	}
}

// valueOf は、出力の中で line + " " で始まる行の、値の部分を返す。
func valueOf(out, line string) (string, bool) {
	for l := range strings.SplitSeq(out, "\n") {
		if v, ok := strings.CutPrefix(l, line+" "); ok {
			return v, true
		}
	}
	return "", false
}

// consistentWithinOutput は、1 回の書き出しの中で一致するかを返す。
// requests_total と _count と +Inf の値を比べる。
// まだ系列がないときは、一致するとみなす。
func consistentWithinOutput(out string) bool {
	total, okTotal := valueOf(out, `ghost_node_http_requests_total`+healthLabels+`}`)
	count, okCount := valueOf(out, `ghost_node_http_request_duration_seconds_count`+healthLabels+`}`)
	inf, okInf := valueOf(out, `ghost_node_http_request_duration_seconds_bucket`+healthLabels+`,le="+Inf"}`)
	if !okTotal && !okCount && !okInf {
		return true
	}
	return okTotal && okCount && okInf && total == count && count == inf
}

func TestConcurrentWriteWhileObserving(t *testing.T) {
	t.Parallel()

	const observers = 20
	const writers = 10
	const perGoroutine = 200

	r := New()
	conn := Connections{Open: 1, Accepted: 2, Rejected: 3}
	start := make(chan struct{})
	var wg sync.WaitGroup
	var faultErrs, writeErrs, inconsistent atomic.Int64

	for range observers {
		wg.Go(func() {
			<-start
			for range perGoroutine {
				r.ObserveRequest("GET", "/v1/health", 200, time.Millisecond)
				if err := r.CountFaultInjection("/v1/health", FaultKindError); err != nil {
					faultErrs.Add(1)
				}
			}
		})
	}
	for range writers {
		wg.Go(func() {
			<-start
			for range perGoroutine {
				var buf bytes.Buffer
				if err := r.WritePrometheus(&buf, conn); err != nil {
					writeErrs.Add(1)
					continue
				}
				if !consistentWithinOutput(buf.String()) {
					inconsistent.Add(1)
				}
			}
		})
	}
	close(start)
	wg.Wait()

	if n := faultErrs.Load(); n != 0 {
		t.Errorf("CountFaultInjection() が %d 回失敗した", n)
	}
	if n := writeErrs.Load(); n != 0 {
		t.Errorf("WritePrometheus() が %d 回失敗した", n)
	}
	if n := inconsistent.Load(); n != 0 {
		t.Errorf("1 回の書き出しの中で値が合わなかった: %d 回", n)
	}

	out := render(t, r, Connections{})
	total := strconv.Itoa(observers * perGoroutine)
	for _, want := range []string{
		`ghost_node_http_requests_total` + healthLabels + `} ` + total,
		`ghost_node_http_request_duration_seconds_count` + healthLabels + `} ` + total,
		`ghost_node_fault_injections_total{target="/v1/health",kind="error"} ` + total,
	} {
		if !hasLine(out, want) {
			t.Errorf("出力に %q がない\n%s", want, out)
		}
	}
}

func TestConcurrentObserveTotals(t *testing.T) {
	t.Parallel()

	const workers = 50
	const perWorker = 200

	r := New()
	start := make(chan struct{})
	var wg sync.WaitGroup
	var faultErrs atomic.Int64
	for range workers {
		wg.Go(func() {
			<-start
			for range perWorker {
				r.ObserveRequest("GET", "/v1/health", 200, time.Millisecond)
				if err := r.CountFaultInjection("/v1/health", FaultKindError); err != nil {
					faultErrs.Add(1)
				}
			}
		})
	}
	close(start)
	wg.Wait()

	if n := faultErrs.Load(); n != 0 {
		t.Fatalf("CountFaultInjection() が %d 回失敗した", n)
	}

	out := render(t, r, Connections{})
	total := strconv.Itoa(workers * perWorker)
	for _, want := range []string{
		`ghost_node_http_requests_total` + healthLabels + `} ` + total,
		`ghost_node_http_request_duration_seconds_count` + healthLabels + `} ` + total,
		`ghost_node_fault_injections_total{target="/v1/health",kind="error"} ` + total,
	} {
		if !hasLine(out, want) {
			t.Errorf("出力に %q がない\n%s", want, out)
		}
	}
}
