// Package dictation serves dictation exercises: the browser reads a sentence
// aloud, the user types it, and it is graded here word by word, ignoring
// letter case and punctuation. Sentences come in levels of difficulty; a
// user works through the ones they have never typed correctly.
package dictation

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/letranquanghuy/english-app/backend/internal/api"
	"github.com/letranquanghuy/english-app/backend/internal/auth"
	"github.com/letranquanghuy/english-app/backend/internal/db"
)

// itemType marks dictation sentences in the attempts table.
const itemType = "dictation_item"

// Handler serves the dictation endpoints of the API.
type Handler struct {
	pool *pgxpool.Pool
}

// New returns a Handler.
func New(pool *pgxpool.Pool) *Handler {
	return &Handler{pool: pool}
}

// GetNextDictation returns the next sentence the user has not typed correctly
// yet, and their progress on each level.
func (h *Handler) GetNextDictation(ctx context.Context, req api.GetNextDictationRequestObject) (api.GetNextDictationResponseObject, error) {
	user, ok := auth.UserFromContext(ctx)
	if !ok {
		return api.GetNextDictation401JSONResponse(unauthenticated()), nil
	}
	var level pgtype.Int2
	if req.Params.Level != nil {
		// 1–3, checked by the request validator.
		level = pgtype.Int2{Int16: int16(*req.Params.Level), Valid: true} //nolint:gosec // 1–3
	}
	q := db.New(h.pool)
	var item *api.DictationItem
	next, err := q.NextDictationItem(ctx, db.NextDictationItemParams{UserID: user.ID, Level: level})
	switch {
	case errors.Is(err, pgx.ErrNoRows): // all done: item stays null
	case err != nil:
		return nil, fmt.Errorf("next item: %w", err)
	default:
		item = &api.DictationItem{Id: next.ID, Level: int(next.Level), Text: next.Text}
	}
	rows, err := q.ListDictationLevels(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("list levels: %w", err)
	}
	levels := make([]api.DictationLevel, 0, len(rows))
	for _, r := range rows {
		levels = append(levels, api.DictationLevel{Level: int(r.Level), ItemCount: r.ItemCount, CorrectCount: r.CorrectCount})
	}
	return api.GetNextDictation200JSONResponse{Item: item, Levels: levels}, nil
}

// AnswerDictation grades what the user typed, saves the attempt and returns
// the sentence.
func (h *Handler) AnswerDictation(ctx context.Context, req api.AnswerDictationRequestObject) (api.AnswerDictationResponseObject, error) {
	user, ok := auth.UserFromContext(ctx)
	if !ok {
		return api.AnswerDictation401JSONResponse(unauthenticated()), nil
	}
	q := db.New(h.pool)
	item, err := q.GetPublishedDictationItem(ctx, req.Id)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.AnswerDictation404JSONResponse(apiError("not_found", "Sentence not found.")), nil
	}
	if err != nil {
		return nil, fmt.Errorf("get item: %w", err)
	}
	correct := Grade(item.Text, req.Body.Answer)
	err = q.CreateAttempt(ctx, db.CreateAttemptParams{
		UserID:     user.ID,
		ItemType:   itemType,
		ItemID:     item.ID,
		UserAnswer: req.Body.Answer,
		IsCorrect:  correct,
	})
	if err != nil {
		return nil, fmt.Errorf("create attempt: %w", err)
	}
	return api.AnswerDictation200JSONResponse{Correct: correct, Text: item.Text}, nil
}

// Grade reports whether answer has the same words as text, in the same
// order (see Words).
func Grade(text, answer string) bool {
	return slices.Equal(Words(text), Words(answer))
}

// apostrophes maps typographic apostrophes (phone keyboards type ’) to '.
var apostrophes = strings.NewReplacer("’", "'", "‘", "'", "ʼ", "'")

// Words splits s into lowercase words for grading. Every character that is
// not a letter, a digit or an apostrophe separates words (so punctuation is
// ignored and "well-known" is two words), and apostrophes at the start or end
// of a word (quotes) are dropped: "Don’t say ‘no’!" → [don't say no].
func Words(s string) []string {
	fields := strings.FieldsFunc(strings.ToLower(apostrophes.Replace(s)), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '\''
	})
	words := fields[:0]
	for _, f := range fields {
		if w := strings.Trim(f, "'"); w != "" {
			words = append(words, w)
		}
	}
	return words
}

func unauthenticated() api.ErrorJSONResponse {
	return apiError("unauthenticated", "Sign in required.")
}

func apiError(code, message string) api.ErrorJSONResponse {
	var e api.ErrorJSONResponse
	e.Error.Code = code
	e.Error.Message = message
	return e
}
