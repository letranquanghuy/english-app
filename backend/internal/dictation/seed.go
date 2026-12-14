package dictation

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/letranquanghuy/english-app/backend/internal/db"
)

// SeedItem is one sentence of content/dictation/*.json ({"items": [...]}).
// Within a level, sentences are served in file order.
type SeedItem struct {
	// Key identifies the sentence across seed runs (e.g. "dictation-1-03").
	// Never reuse a key for a different sentence: attempts point at it.
	Key   string `json:"key"`
	Level int16  `json:"level"` // 1–3, short and easy to longer
	Text  string `json:"text"`
}

// ReadSeedFile decodes a dictation file, rejecting unknown fields (typos) and
// sentences that could not be graded fairly.
func ReadSeedFile(r io.Reader) ([]SeedItem, error) {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	var file struct {
		Items []SeedItem `json:"items"`
	}
	if err := dec.Decode(&file); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	if len(file.Items) == 0 {
		return nil, fmt.Errorf("no items")
	}
	seen := map[string]bool{}
	for i, it := range file.Items {
		switch {
		case it.Key == "" || len(Words(it.Text)) == 0:
			return nil, fmt.Errorf("item %d (%q): key and text are required", i, it.Key)
		case it.Level < 1 || it.Level > 3:
			return nil, fmt.Errorf("item %d (%q): level must be 1, 2 or 3", i, it.Key)
		case strings.ContainsFunc(it.Text, unicode.IsDigit):
			// Speech reads "3" as "three", and the learner may type either.
			return nil, fmt.Errorf("item %d (%q): write numbers as words", i, it.Key)
		case seen[it.Key]:
			return nil, fmt.Errorf("item %d: duplicate key %q", i, it.Key)
		}
		seen[it.Key] = true
	}
	return file.Items, nil
}

// UpsertItems inserts or updates sentences by key, all or nothing. Running it
// again with the same content changes nothing.
func UpsertItems(ctx context.Context, pool *pgxpool.Pool, items []SeedItem) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := db.New(tx)
	for i, it := range items {
		err := q.UpsertDictationItem(ctx, db.UpsertDictationItemParams{
			Key:       it.Key,
			Text:      it.Text,
			Level:     it.Level,
			SortOrder: int32(i + 1), //nolint:gosec // a few dozen sentences per file
		})
		if err != nil {
			return fmt.Errorf("upsert item %q: %w", it.Key, err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}
