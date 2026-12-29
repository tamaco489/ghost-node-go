// Command server は、API サーバーを起動する。
package main

import (
	"cmp"
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/tamaco489/ghost-node-go/internal/adapter/handler"
	"github.com/tamaco489/ghost-node-go/internal/infrastructure/httpserver"
)

// 外から接続できないように、既定ではループバックだけで待ち受ける。
const defaultAddr = "127.0.0.1:28080"

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	addr := cmp.Or(os.Getenv("SERVER_ADDR"), defaultAddr)
	slog.Info("server starting", "addr", addr)
	return httpserver.Run(ctx, addr, handler.NewRouter())
}
