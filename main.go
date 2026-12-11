// loft keeps homing's pigeons: it takes a letter, flies it across the map, and delivers it.
package main

import (
	"cmp"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Ouzx/loft/db"
)

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))
	if err := run(); err != nil {
		slog.Error("the loft is closed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	store, err := db.Open(cmp.Or(os.Getenv("LOFT_DB"), "loft.db"))
	if err != nil {
		return err
	}
	defer store.Close()

	server := &http.Server{
		Addr:              cmp.Or(os.Getenv("LOFT_ADDR"), ":8149"),
		Handler:           routes(store, time.Now),
		ReadHeaderTimeout: 5 * time.Second,
	}
	// On a stop signal, let the requests under way finish.
	closed := make(chan error, 1)
	go func() {
		<-ctx.Done()
		last, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		closed <- server.Shutdown(last)
	}()

	slog.Info("the loft is open", "addr", server.Addr)
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return <-closed
}
