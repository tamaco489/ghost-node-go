package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// fakeObserver は、数えられた要求を順に覚える。
type fakeObserver struct {
	got []observation
}

type observation struct {
	method   string
	endpoint string
	status   int
	d        time.Duration
}

func (f *fakeObserver) ObserveRequest(method, endpoint string, status int, d time.Duration) {
	f.got = append(f.got, observation{method: method, endpoint: endpoint, status: status, d: d})
}

// 数える endpoint は、登録したパスの形。合うルートがなければ unmatched。
func TestObservedEndpointAndStatus(t *testing.T) {
	tests := map[string]struct {
		method       string
		path         string
		wantEndpoint string
		wantStatus   int
	}{
		"登録したパスは、メソッドを除いた形で数える": {
			method:       http.MethodGet,
			path:         "/v1/health",
			wantEndpoint: "/v1/health",
			wantStatus:   http.StatusOK,
		},
		"HEAD も登録したパスに数える": {
			method:       http.MethodHead,
			path:         "/v1/health",
			wantEndpoint: "/v1/health",
			wantStatus:   http.StatusOK,
		},
		"知らないパスは unmatched": {
			method:       http.MethodGet,
			path:         "/v1/no-such-path-123",
			wantEndpoint: "unmatched",
			wantStatus:   http.StatusNotFound,
		},
		"パスは合うがメソッドが違うときは unmatched": {
			method:       http.MethodPost,
			path:         "/v1/health",
			wantEndpoint: "unmatched",
			wantStatus:   http.StatusMethodNotAllowed,
		},
		"標準でないメソッドは unmatched": {
			method:       "FOO",
			path:         "/v1/health",
			wantEndpoint: "unmatched",
			wantStatus:   http.StatusNotImplemented,
		},
		"負荷用では /metrics が 404 で、unmatched として数える": {
			method:       http.MethodGet,
			path:         "/metrics",
			wantEndpoint: "unmatched",
			wantStatus:   http.StatusNotFound,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			obs := &fakeObserver{}
			rec := httptest.NewRecorder()
			newRouter(newLoadMux(), obs, time.Now).ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))

			if len(obs.got) != 1 {
				t.Fatalf("observed %d requests, want 1", len(obs.got))
			}
			got := obs.got[0]
			if got.endpoint != tt.wantEndpoint {
				t.Errorf("endpoint = %q, want %q", got.endpoint, tt.wantEndpoint)
			}
			if got.status != tt.wantStatus {
				t.Errorf("status = %d, want %d", got.status, tt.wantStatus)
			}
			if got.method != tt.method {
				t.Errorf("method = %q, want %q", got.method, tt.method)
			}
		})
	}
}

// 応答を返し終える前に相手が切ったら、status は 499 になる。
// ハンドラーの中で文脈を終わらせ、相手が切ったことを作る。
func TestClientClosedBeforeResponseIs499(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/slow", func(w http.ResponseWriter, _ *http.Request) {
		cancel()
		w.WriteHeader(http.StatusOK)
	})
	obs := &fakeObserver{}
	req := httptest.NewRequest(http.MethodGet, "/v1/slow", nil).WithContext(ctx)

	newRouter(mux, obs, time.Now).ServeHTTP(httptest.NewRecorder(), req)

	if len(obs.got) != 1 {
		t.Fatalf("observed %d requests, want 1", len(obs.got))
	}
	if got := obs.got[0]; got.status != statusClientClosedRequest || got.endpoint != "/v1/slow" {
		t.Errorf("observed = %+v, want status 499 and endpoint /v1/slow", got)
	}
}

// 時間は、ハンドラーに入ってから出るまでの差。
func TestDurationIsFromEntryToExit(t *testing.T) {
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	times := []time.Time{base, base.Add(7 * time.Millisecond)}
	now := func() time.Time {
		t := times[0]
		times = times[1:]
		return t
	}
	obs := &fakeObserver{}
	newRouter(newLoadMux(), obs, now).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/v1/health", nil))

	if len(obs.got) != 1 {
		t.Fatalf("observed %d requests, want 1", len(obs.got))
	}
	if got, want := obs.got[0].d, 7*time.Millisecond; got != want {
		t.Errorf("duration = %v, want %v", got, want)
	}
}

// newLoadMux は、NewRouter と同じパスを登録した ServeMux を返す。
func newLoadMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/health", health)
	return mux
}
