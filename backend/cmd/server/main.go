// Command server runs the IELTS trainer API.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/caio-andres/english-proficiency-prep/backend/internal/api"
	"github.com/caio-andres/english-proficiency-prep/backend/internal/content"
	"github.com/caio-andres/english-proficiency-prep/backend/internal/grading"
	"github.com/caio-andres/english-proficiency-prep/backend/internal/store"
)

func main() {
	var (
		addr   = flag.String("addr", envOr("ADDR", ":8080"), "listen address")
		dbPath = flag.String("db", envOr("DB_PATH", "ielts.db"), "SQLite file path")
		origin = flag.String("cors-origin", envOr("CORS_ORIGIN", "http://localhost:3000"), "allowed CORS origin")
		engine = flag.String("grader", envOr("GRADER", "auto"), "writing/speaking marker: auto | claude | heuristic")
		bin    = flag.String("claude-bin", envOr("CLAUDE_BIN", "claude"), "Claude Code CLI used by the claude grader")
		model  = flag.String("grader-model", envOr("GRADER_MODEL", "sonnet"), "model the claude grader asks for")
		lang   = flag.String("grader-lang", envOr("GRADER_LANG", "Brazilian Portuguese"), "language of the examiner's feedback")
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

	grader, err := newGrader(*engine, *bin, *model, *lang, log)
	if err != nil {
		log.Error("grader", "err", err)
		os.Exit(1)
	}

	app := &api.Server{Store: st, Bank: bank, Grader: grader, Log: log}
	app.ResumeAssessments(context.Background())

	srv := &http.Server{
		Addr:              *addr,
		Handler:           app.Routes(*origin),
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

	log.Info("listening", "addr", *addr, "db", *dbPath, "cors", *origin, "grader", grader.Info().Engine)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Error("serve", "err", err)
		os.Exit(1)
	}
	<-idle
	log.Info("stopped")
}

// newGrader picks the Writing and Speaking marker. "auto" uses the
// Claude CLI when it is installed, the offline heuristic when it is not;
// with the CLI, the heuristic still answers whenever a call fails.
func newGrader(engine, bin, model, lang string, log *slog.Logger) (grading.Grader, error) {
	switch engine {
	case "heuristic":
		return grading.Heuristic{}, nil
	case "claude", "auto":
		c, err := grading.NewClaude(bin, model, lang)
		if err != nil {
			if engine == "claude" {
				return nil, err
			}
			log.Warn("claude CLI not found; marking with the offline heuristic", "err", err)
			return grading.Heuristic{}, nil
		}
		return grading.Fallback{Primary: c, Secondary: grading.Heuristic{}}, nil
	}
	return nil, fmt.Errorf("unknown grader %q (want auto, claude or heuristic)", engine)
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
