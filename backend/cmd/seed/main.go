// Command seed loads content JSON into the database. It is idempotent: run it
// again after editing content/ and rows are updated in place.
//
// For now it only loads vocabulary (content/vocab/*.json); grammar and
// dictation come in Step 6.
//
//	go run ./cmd/seed               # from backend/, reads ../content
//	go run ./cmd/seed -content DIR
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/letranquanghuy/english-app/backend/internal/vocab"
)

func main() {
	contentDir := flag.String("content", "../content", "content directory")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger, *contentDir); err != nil {
		logger.Error("seed failed", "err", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger, contentDir string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return fmt.Errorf("create db pool: %w", err)
	}
	defer pool.Close()

	files, err := filepath.Glob(filepath.Join(contentDir, "vocab", "*.json"))
	if err != nil {
		return fmt.Errorf("list vocab files: %w", err)
	}
	if len(files) == 0 {
		return fmt.Errorf("no vocab files in %s", filepath.Join(contentDir, "vocab"))
	}
	for _, path := range files {
		words, err := readWords(path)
		if err != nil {
			return err
		}
		if err := vocab.UpsertWords(ctx, pool, words); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		logger.Info("seeded vocab", "file", path, "words", len(words))
	}
	return nil
}

func readWords(path string) ([]vocab.SeedWord, error) {
	f, err := os.Open(path) //nolint:gosec // path comes from the operator's own content dir
	if err != nil {
		return nil, fmt.Errorf("open: %w", err)
	}
	defer func() { _ = f.Close() }()
	words, err := vocab.ReadSeedFile(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return words, nil
}
