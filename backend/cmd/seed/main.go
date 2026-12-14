// Command seed loads content JSON into the database. It is idempotent: run it
// again after editing content/ and rows are updated in place.
//
// It loads vocabulary (content/vocab/*.json), grammar topics
// (content/grammar/*.json, one topic per file) and dictation sentences
// (content/dictation/*.json).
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

	"github.com/letranquanghuy/english-app/backend/internal/dictation"
	"github.com/letranquanghuy/english-app/backend/internal/grammar"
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

	if err := seedVocab(ctx, logger, pool, contentDir); err != nil {
		return err
	}
	if err := seedGrammar(ctx, logger, pool, contentDir); err != nil {
		return err
	}
	return seedDictation(ctx, logger, pool, contentDir)
}

func seedVocab(ctx context.Context, logger *slog.Logger, pool *pgxpool.Pool, contentDir string) error {
	files, err := contentFiles(contentDir, "vocab")
	if err != nil {
		return err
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

func seedGrammar(ctx context.Context, logger *slog.Logger, pool *pgxpool.Pool, contentDir string) error {
	files, err := contentFiles(contentDir, "grammar")
	if err != nil {
		return err
	}
	for _, path := range files {
		topic, err := readTopic(path)
		if err != nil {
			return err
		}
		if err := grammar.UpsertTopic(ctx, pool, topic); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		logger.Info("seeded grammar", "file", path, "topic", topic.Slug, "questions", len(topic.Questions))
	}
	return nil
}

func seedDictation(ctx context.Context, logger *slog.Logger, pool *pgxpool.Pool, contentDir string) error {
	files, err := contentFiles(contentDir, "dictation")
	if err != nil {
		return err
	}
	for _, path := range files {
		items, err := readDictation(path)
		if err != nil {
			return err
		}
		if err := dictation.UpsertItems(ctx, pool, items); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		logger.Info("seeded dictation", "file", path, "items", len(items))
	}
	return nil
}

// contentFiles lists contentDir/kind/*.json; there must be at least one.
func contentFiles(contentDir, kind string) ([]string, error) {
	dir := filepath.Join(contentDir, kind)
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, fmt.Errorf("list %s files: %w", kind, err)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no %s files in %s", kind, dir)
	}
	return files, nil
}

func readTopic(path string) (grammar.SeedTopic, error) {
	f, err := os.Open(path) //nolint:gosec // path comes from the operator's own content dir
	if err != nil {
		return grammar.SeedTopic{}, fmt.Errorf("open: %w", err)
	}
	defer func() { _ = f.Close() }()
	topic, err := grammar.ReadSeedFile(f)
	if err != nil {
		return grammar.SeedTopic{}, fmt.Errorf("%s: %w", path, err)
	}
	return topic, nil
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

func readDictation(path string) ([]dictation.SeedItem, error) {
	f, err := os.Open(path) //nolint:gosec // path comes from the operator's own content dir
	if err != nil {
		return nil, fmt.Errorf("open: %w", err)
	}
	defer func() { _ = f.Close() }()
	items, err := dictation.ReadSeedFile(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return items, nil
}
