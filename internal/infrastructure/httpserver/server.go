// Package httpserver は、HTTP サーバーの起動と停止を行う。
package httpserver

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"
)

const (
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 10 * time.Second
	writeTimeout      = 10 * time.Second
	idleTimeout       = 60 * time.Second
	shutdownTimeout   = 10 * time.Second
)

// Server は、1 つの待ち受けの設定を表す。
type Server struct {
	Addr    string
	Handler http.Handler
	// Limiter が nil のときは、接続の上限がなく、数も取らない。
	Limiter *Limiter
}

// Run は、すべての Server の待ち受けを始め、ctx が終わるまで続ける。
// 止めるときは、すべての Server を止め、処理中の要求を待ってから返す。
// どれかのアドレスを開けなかったときは、開けたものを閉じて返す。
func Run(ctx context.Context, servers ...Server) error {
	listeners, err := listenAll(servers)
	if err != nil {
		return err
	}

	httpServers := make([]*http.Server, len(servers))
	serveErr := make(chan error, len(servers))
	for i, s := range servers {
		httpServers[i] = newHTTPServer(s.Handler)
		go func(srv *http.Server, ln net.Listener) {
			serveErr <- srv.Serve(ln)
		}(httpServers[i], listeners[i])
	}

	// serveErr は、Serve が戻るたびに 1 つ届く。
	pending := len(servers)
	var firstErr error
	select {
	case err := <-serveErr:
		pending--
		firstErr = fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	if err := shutdownAll(ctx, httpServers); err != nil && firstErr == nil {
		firstErr = err
	}
	for ; pending > 0; pending-- {
		if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) && firstErr == nil {
			firstErr = fmt.Errorf("serve: %w", err)
		}
	}
	return firstErr
}

// listenAll は、すべての Server のアドレスを開く。
// どれかを開けなかったときは、開けたものを閉じて error を返す。
func listenAll(servers []Server) ([]net.Listener, error) {
	listeners := make([]net.Listener, 0, len(servers))
	for _, s := range servers {
		ln, err := net.Listen("tcp", s.Addr)
		if err != nil {
			for _, opened := range listeners {
				_ = opened.Close()
			}
			return nil, fmt.Errorf("listen: %w", err)
		}
		if s.Limiter != nil {
			ln = s.Limiter.Listener(ln)
		}
		listeners = append(listeners, ln)
	}
	return listeners, nil
}

// newHTTPServer は、期限を付けた http.Server を返す。
func newHTTPServer(handler http.Handler) *http.Server {
	return &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}
}

// shutdownAll は、すべての http.Server を並行に止め、終わるまで待つ。
// ctx が終わっていても止めきるため、期限を付け直して使う。
func shutdownAll(ctx context.Context, servers []*http.Server) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()

	errs := make(chan error, len(servers))
	for _, srv := range servers {
		go func() {
			errs <- srv.Shutdown(ctx)
		}()
	}
	var firstErr error
	for range servers {
		if err := <-errs; err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if firstErr != nil {
		return fmt.Errorf("shutdown: %w", firstErr)
	}
	return nil
}
