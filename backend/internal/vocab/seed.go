package vocab

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/letranquanghuy/english-app/backend/internal/db"
)

// SeedFile is the format of content/vocab/*.json.
type SeedFile struct {
	Words []SeedWord `json:"words"`
}

// SeedWord is one word as written in content/vocab/*.json.
type SeedWord struct {
	Lemma     string `json:"lemma"`
	POS       string `json:"pos"`
	IPA       string `json:"ipa"`
	MeaningVi string `json:"meaning_vi"`
	ExampleEn string `json:"example_en"`
	ExampleVi string `json:"example_vi"`
	NGSLRank  int32  `json:"ngsl_rank"`
}

// ReadSeedFile decodes a content file, rejecting unknown fields (typos) and
// words with a missing field.
func ReadSeedFile(r io.Reader) ([]SeedWord, error) {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	var f SeedFile
	if err := dec.Decode(&f); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	for i, w := range f.Words {
		if w.Lemma == "" || w.POS == "" || w.IPA == "" || w.MeaningVi == "" ||
			w.ExampleEn == "" || w.ExampleVi == "" || w.NGSLRank <= 0 {
			return nil, fmt.Errorf("word %d (%q): every field is required", i, w.Lemma)
		}
	}
	if len(f.Words) == 0 {
		return nil, errors.New("no words")
	}
	return f.Words, nil
}

// UpsertWords inserts or updates words by lemma, all or nothing. Running it
// again with the same words changes nothing.
func UpsertWords(ctx context.Context, pool *pgxpool.Pool, words []SeedWord) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := db.New(tx)
	for _, w := range words {
		err := q.UpsertWord(ctx, db.UpsertWordParams{
			Lemma:     w.Lemma,
			Pos:       w.POS,
			Ipa:       w.IPA,
			MeaningVi: w.MeaningVi,
			ExampleEn: w.ExampleEn,
			ExampleVi: w.ExampleVi,
			NgslRank:  w.NGSLRank,
		})
		if err != nil {
			return fmt.Errorf("upsert %q: %w", w.Lemma, err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}
