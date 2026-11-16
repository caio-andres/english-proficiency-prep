// Command server runs the IELTS trainer API.
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/caio-andres/english-proficiency-prep/backend/internal/api"
	"github.com/caio-andres/english-proficiency-prep/backend/internal/content"
	"github.com/caio-andres/english-proficiency-prep/backend/internal/store"
)

func main() {
	var (
		addr   = flag.String("addr", envOr("ADDR", ":8080"), "listen address")
		dbPath = flag.String("db", envOr("DB_PATH", "ielts.db"), "SQLite file path")
		origin = flag.String("cors-origin", envOr("CORS_ORIGIN", "http://localhost:3000"), "allowed CORS origin")
	)
	flag.Parse()

	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	bank, err := content.Load()
	if err != nil {
		log.Error("load content", "err", err)
		os.Exit(1)
	}

	st, err := store.OpenSQLite(*dbPath)
	if err != nil {
		log.Error("open store", "err", err)
		os.Exit(1)
	}
	defer st.Close()

	srv := &http.Server{
		Addr:              *addr,
		Handler:           (&api.Server{Store: st, Bank: bank, Log: log}).Routes(*origin),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// Shut down cleanly so an in-flight SQLite write is never cut off.
	idle := make(chan struct{})
	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
		<-sig

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			log.Error("shutdown", "err", err)
		}
		close(idle)
	}()

	log.Info("listening", "addr", *addr, "db", *dbPath, "cors", *origin)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Error("serve", "err", err)
		os.Exit(1)
	}
	<-idle
	log.Info("stopped")
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
