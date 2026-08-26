package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"shengqiku/internal/application"
	"shengqiku/internal/httpapi"
	"shengqiku/internal/store"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "声契库启动失败：", err)
		os.Exit(1)
	}
}
func run(args []string) error {
	cfg, err := parseConfig(args)
	if err != nil {
		return err
	}
	dataDir := cfg.dataDir
	if cfg.selfCheck {
		dataDir, err = os.MkdirTemp("", "shengqiku-selfcheck-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(dataDir)
	}
	repo, err := store.Open(dataDir)
	if err != nil {
		return fmt.Errorf("恢复事件存储：%w", err)
	}
	defer repo.Close()
	app := application.New(repo)
	defer app.Close()
	api := httpapi.New(app)
	listener, err := net.Listen("tcp", cfg.addr)
	if err != nil {
		return err
	}
	server := &http.Server{Handler: api.Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	serveErr := make(chan error, 1)
	go func() { serveErr <- server.Serve(listener) }()
	if cfg.selfCheck {
		ctx, cancel := context.WithTimeout(context.Background(), cfg.timeout)
		defer cancel()
		err = runSelfCheck(ctx, "http://"+listener.Addr().String())
		shutdownCtx, stop := context.WithTimeout(context.Background(), 3*time.Second)
		defer stop()
		_ = server.Shutdown(shutdownCtx)
		serveResult := <-serveErr
		if serveResult != nil && !errors.Is(serveResult, http.ErrServerClosed) {
			return serveResult
		}
		return err
	}
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	select {
	case <-signals:
	case err = <-serveErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return server.Shutdown(ctx)
}
