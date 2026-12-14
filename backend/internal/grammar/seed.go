package grammar

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"slices"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/letranquanghuy/english-app/backend/internal/db"
)

// SeedTopic is the format of content/grammar/*.json: one topic per file.
type SeedTopic struct {
	Slug      string         `json:"slug"`
	Title     string         `json:"title"`
	SortOrder int32          `json:"sort_order"`
	LessonMd  string         `json:"lesson_md"`
	Questions []SeedQuestion `json:"questions"`
}

// SeedQuestion is one question of a topic, in display order.
type SeedQuestion struct {
	// Key identifies the question across seed runs (e.g. "present-simple-03").
	// Never reuse a key for a different question: attempts point at it.
	Key          string   `json:"key"`
	Kind         string   `json:"kind"` // "mcq" or "fill"
	Prompt       string   `json:"prompt"`
	Options      []string `json:"options,omitempty"`      // mcq only
	Answer       string   `json:"answer"`                 // mcq: one of options
	Alternatives []string `json:"alternatives,omitempty"` // fill only: other accepted answers
	Explanation  string   `json:"explanation"`            // in Vietnamese
}

// ReadSeedFile decodes a topic file, rejecting unknown fields (typos) and
// questions that could not be graded.
func ReadSeedFile(r io.Reader) (SeedTopic, error) {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	var t SeedTopic
	if err := dec.Decode(&t); err != nil {
		return SeedTopic{}, fmt.Errorf("decode: %w", err)
	}
	if t.Slug == "" || t.Title == "" || t.LessonMd == "" || t.SortOrder <= 0 {
		return SeedTopic{}, fmt.Errorf("topic %q: slug, title, lesson_md and sort_order are required", t.Slug)
	}
	if len(t.Questions) == 0 {
		return SeedTopic{}, fmt.Errorf("topic %q: no questions", t.Slug)
	}
	seen := map[string]bool{}
	for i, q := range t.Questions {
		if err := checkQuestion(q); err != nil {
			return SeedTopic{}, fmt.Errorf("question %d (%q): %w", i, q.Key, err)
		}
		if seen[q.Key] {
			return SeedTopic{}, fmt.Errorf("question %d: duplicate key %q", i, q.Key)
		}
		seen[q.Key] = true
	}
	return t, nil
}

func checkQuestion(q SeedQuestion) error {
	if q.Key == "" || q.Prompt == "" || q.Answer == "" || q.Explanation == "" {
		return fmt.Errorf("key, prompt, answer and explanation are required")
	}
	switch q.Kind {
	case KindMCQ:
		if len(q.Options) < 2 {
			return fmt.Errorf("mcq needs at least 2 options")
		}
		if !slices.Contains(q.Options, q.Answer) {
			return fmt.Errorf("answer %q is not one of the options", q.Answer)
		}
		if len(q.Alternatives) > 0 {
			return fmt.Errorf("alternatives are for fill questions only")
		}
	case KindFill:
		if len(q.Options) > 0 {
			return fmt.Errorf("options are for mcq questions only")
		}
		if slices.Contains(q.Alternatives, "") {
			return fmt.Errorf("empty alternative")
		}
	default:
		return fmt.Errorf("kind must be %q or %q", KindMCQ, KindFill)
	}
	return nil
}

// UpsertTopic inserts or updates a topic by slug and its questions by key,
// all or nothing. Running it again with the same content changes nothing.
func UpsertTopic(ctx context.Context, pool *pgxpool.Pool, t SeedTopic) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := db.New(tx)
	topicID, err := q.UpsertGrammarTopic(ctx, db.UpsertGrammarTopicParams{
		Slug:      t.Slug,
		Title:     t.Title,
		LessonMd:  t.LessonMd,
		SortOrder: t.SortOrder,
	})
	if err != nil {
		return fmt.Errorf("upsert topic %q: %w", t.Slug, err)
	}
	for i, sq := range t.Questions {
		err := q.UpsertQuestion(ctx, db.UpsertQuestionParams{
			Key:          sq.Key,
			TopicID:      topicID,
			SortOrder:    int32(i + 1), //nolint:gosec // a handful of questions per topic
			Kind:         sq.Kind,
			Prompt:       sq.Prompt,
			Options:      nonNil(sq.Options), // nil would be stored as JSON null
			Answer:       sq.Answer,
			Alternatives: nonNil(sq.Alternatives),
			Explanation:  sq.Explanation,
		})
		if err != nil {
			return fmt.Errorf("upsert question %q: %w", sq.Key, err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
