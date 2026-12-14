// Package vocab serves vocabulary flashcards, scheduled with FSRS.
//
// Each (user, word) pair has one card holding its FSRS state. A word gets a
// card the first time it is shown (GetDueCards): at most NewPerDay new cards
// a day (in the user's timezone), and only while the user has fewer than
// NewPerDay cards still New. After that, FSRS alone decides when each card is
// due again.
package vocab

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/open-spaced-repetition/go-fsrs/v4"

	"github.com/letranquanghuy/english-app/backend/internal/api"
	"github.com/letranquanghuy/english-app/backend/internal/auth"
	"github.com/letranquanghuy/english-app/backend/internal/db"
)

const (
	// NewPerDay is how many new words a user meets per day, counted in their
	// timezone. It also caps how many cards can sit unreviewed in state New.
	NewPerDay = 20
	// maxDueCards caps one GetDueCards response.
	maxDueCards = 200
)

// Handler serves the vocab endpoints of the API.
type Handler struct {
	pool      *pgxpool.Pool
	scheduler *fsrs.FSRS
	now       func() time.Time
}

// New returns a Handler. now is time.Now in production; tests pass a fake clock.
func New(pool *pgxpool.Pool, now func() time.Time) *Handler {
	return &Handler{
		pool:      pool,
		scheduler: fsrs.NewFSRS(fsrs.DefaultParam()),
		now:       now,
	}
}

// GetDueCards introduces today's new words, then lists every due card.
func (h *Handler) GetDueCards(ctx context.Context, _ api.GetDueCardsRequestObject) (api.GetDueCardsResponseObject, error) {
	user, ok := auth.UserFromContext(ctx)
	if !ok {
		return api.GetDueCards401JSONResponse{ErrorJSONResponse: unauthenticated()}, nil
	}
	now := h.now().UTC()
	q := db.New(h.pool)

	err := q.IntroduceNewCards(ctx, db.IntroduceNewCardsParams{
		UserID:     user.ID,
		Now:        now,
		DailyLimit: NewPerDay,
	})
	if err != nil {
		return nil, fmt.Errorf("introduce new cards: %w", err)
	}
	rows, err := q.ListDueCards(ctx, db.ListDueCardsParams{UserID: user.ID, Now: now, MaxCards: maxDueCards})
	if err != nil {
		return nil, fmt.Errorf("list due cards: %w", err)
	}
	cards := make([]api.VocabCard, 0, len(rows))
	for _, r := range rows {
		cards = append(cards, toAPI(r.Card, r.Word))
	}
	return api.GetDueCards200JSONResponse{Cards: cards}, nil
}

// ReviewCard applies one FSRS review to the user's card and logs it.
func (h *Handler) ReviewCard(ctx context.Context, req api.ReviewCardRequestObject) (api.ReviewCardResponseObject, error) {
	user, ok := auth.UserFromContext(ctx)
	if !ok {
		return api.ReviewCard401JSONResponse(unauthenticated()), nil
	}
	// The OpenAPI validator has already checked that rating is in [1, 4].
	rating := fsrs.Rating(req.Body.Rating) //nolint:gosec // range checked by the spec
	now := h.now().UTC()

	tx, err := h.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }() // no-op after Commit
	q := db.New(tx)

	row, err := q.GetCardForUpdate(ctx, db.GetCardForUpdateParams{ID: req.Id, UserID: user.ID})
	if errors.Is(err, pgx.ErrNoRows) {
		// Also for another user's card: do not reveal that it exists.
		return api.ReviewCard404JSONResponse(apiError("not_found", "Card not found.")), nil
	}
	if err != nil {
		return nil, fmt.Errorf("get card: %w", err)
	}

	next, err := h.scheduler.Next(toFSRS(row.Card), now, rating)
	if err != nil {
		return nil, fmt.Errorf("fsrs next: %w", err)
	}
	card := fromFSRS(row.Card, next.Card)

	err = q.UpdateCardSchedule(ctx, db.UpdateCardScheduleParams{
		ID:             card.ID,
		Due:            card.Due,
		Stability:      card.Stability,
		Difficulty:     card.Difficulty,
		ScheduledDays:  card.ScheduledDays,
		Reps:           card.Reps,
		Lapses:         card.Lapses,
		State:          card.State,
		RemainingSteps: card.RemainingSteps,
		LastReview:     card.LastReview,
	})
	if err != nil {
		return nil, fmt.Errorf("update card: %w", err)
	}
	err = q.CreateReviewLog(ctx, db.CreateReviewLogParams{
		CardID:     card.ID,
		Rating:     int16(rating),
		State:      row.Card.State, // state before this review
		ReviewedAt: now,
	})
	if err != nil {
		return nil, fmt.Errorf("create review log: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}
	return api.ReviewCard200JSONResponse(toAPI(card, row.Word)), nil
}

// toFSRS converts a stored card to go-fsrs's Card. Counters are never
// negative (they only grow from 0), so the conversions cannot overflow.
func toFSRS(c db.Card) fsrs.Card {
	fc := fsrs.Card{
		Due:            c.Due,
		Stability:      c.Stability,
		Difficulty:     c.Difficulty,
		ScheduledDays:  uint64(c.ScheduledDays), //nolint:gosec // never negative
		Reps:           uint64(c.Reps),          //nolint:gosec // never negative
		Lapses:         uint64(c.Lapses),        //nolint:gosec // never negative
		State:          fsrs.State(c.State),     //nolint:gosec // CHECK (state BETWEEN 0 AND 3)
		RemainingSteps: int(c.RemainingSteps),
	}
	if c.LastReview != nil {
		fc.LastReview = *c.LastReview
	}
	return fc
}

// fromFSRS returns c with its schedule replaced by fc's.
func fromFSRS(c db.Card, fc fsrs.Card) db.Card {
	c.Due = fc.Due
	c.Stability = fc.Stability
	c.Difficulty = fc.Difficulty
	c.ScheduledDays = int64(fc.ScheduledDays)   //nolint:gosec // at most MaximumInterval (36500)
	c.Reps = int64(fc.Reps)                     //nolint:gosec // one per review
	c.Lapses = int64(fc.Lapses)                 //nolint:gosec // at most Reps
	c.State = int16(fc.State)                   // 0..3
	c.RemainingSteps = int32(fc.RemainingSteps) //nolint:gosec // a few learning steps
	if !fc.LastReview.IsZero() {
		lr := fc.LastReview
		c.LastReview = &lr
	}
	return c
}

var stateNames = map[int16]api.VocabCardState{
	int16(fsrs.New):        api.VocabCardStateNew,
	int16(fsrs.Learning):   api.VocabCardStateLearning,
	int16(fsrs.Review):     api.VocabCardStateReview,
	int16(fsrs.Relearning): api.VocabCardStateRelearning,
}

func toAPI(c db.Card, w db.Word) api.VocabCard {
	return api.VocabCard{
		Id:     c.ID,
		State:  stateNames[c.State],
		Due:    c.Due,
		Reps:   c.Reps,
		Lapses: c.Lapses,
		Word: api.Word{
			Lemma:     w.Lemma,
			Pos:       w.Pos,
			Ipa:       w.Ipa,
			MeaningVi: w.MeaningVi,
			ExampleEn: w.ExampleEn,
			ExampleVi: w.ExampleVi,
		},
	}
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
