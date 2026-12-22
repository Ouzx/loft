// loft keeps homing's pigeons: it takes a letter, flies it across the map, and delivers it.
package main

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Ouzx/loft/clock"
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
	now, err := loftTime(ctx, store)
	if err != nil {
		return err
	}

	server := &http.Server{
		Addr:              cmp.Or(os.Getenv("LOFT_ADDR"), ":8149"),
		Handler:           routes(store, now),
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

// loftTime is the clock the whole loft goes by. A fast one gets ahead of the wall, so after a restart
// it goes on from the last letter: a pigeon can't be in the air before it left.
func loftTime(ctx context.Context, store *sql.DB) (func() time.Time, error) {
	speed, err := clock.Speed(cmp.Or(os.Getenv("LOFT_SPEED"), "1"))
	if err != nil {
		return nil, err
	}
	start := time.Now()
	last, err := db.New(store).LastLeft(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if last.After(start) {
		start = last
	}
	return clock.Fast(start, speed, time.Now), nil
}
