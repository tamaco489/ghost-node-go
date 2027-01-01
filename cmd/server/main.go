// Command server は、API サーバーを起動する。
package main

import (
	"cmp"
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/tamaco489/ghost-node-go/internal/adapter/handler"
	"github.com/tamaco489/ghost-node-go/internal/infrastructure/httpserver"
	"github.com/tamaco489/ghost-node-go/internal/infrastructure/metrics"
)

// 外から接続できないように、既定ではループバックだけで待ち受ける。
const (
	defaultAddr      = "127.0.0.1:28080"
	defaultAdminAddr = "127.0.0.1:29090"
)

// 同時に開ける接続の上限。負荷用と管理用で分ける。
const (
	loadMaxConns  = 4096
	adminMaxConns = 64
)

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	s := newStack()
	addr := cmp.Or(os.Getenv("SERVER_ADDR"), defaultAddr)
	adminAddr := cmp.Or(os.Getenv("ADMIN_ADDR"), defaultAdminAddr)
	slog.Info("server starting", "addr", addr, "admin_addr", adminAddr)
	return httpserver.Run(ctx, s.servers(addr, adminAddr)...)
}

// stack は、2 つのポートの部品を組み立てた結果を持つ。
type stack struct {
	load         http.Handler
	admin        http.Handler
	loadLimiter  *httpserver.Limiter
	adminLimiter *httpserver.Limiter
}

// newStack は、負荷用と管理用の部品を組み立てる。
// 負荷用の要求と接続だけを数え、管理用の /metrics はそれを出す。
func newStack() stack {
	reg := metrics.New()
	loadLimiter := httpserver.NewLimiter(loadMaxConns)
	adminLimiter := httpserver.NewLimiter(adminMaxConns)
	exporter := metrics.NewExporter(reg, loadLimiter.Connections)
	return stack{
		load:         handler.NewRouter(reg),
		admin:        handler.NewAdminRouter(exporter),
		loadLimiter:  loadLimiter,
		adminLimiter: adminLimiter,
	}
}

// servers は、負荷用、管理用の順に、待ち受けの設定を返す。
func (s stack) servers(addr, adminAddr string) []httpserver.Server {
	return []httpserver.Server{
		{Addr: addr, Handler: s.load, Limiter: s.loadLimiter},
		{Addr: adminAddr, Handler: s.admin, Limiter: s.adminLimiter},
	}
}
