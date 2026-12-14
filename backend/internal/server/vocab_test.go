package server_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/letranquanghuy/english-app/backend/internal/vocab"
)

type vocabCard struct {
	ID     int64     `json:"id"`
	State  string    `json:"state"`
	Due    time.Time `json:"due"`
	Reps   int64     `json:"reps"`
	Lapses int64     `json:"lapses"`
	Word   struct {
		Lemma     string `json:"lemma"`
		MeaningVi string `json:"meaningVi"`
	} `json:"word"`
}

func (e *testEnv) dueCards(t *testing.T, c *http.Client) []vocabCard {
	t.Helper()
	resp := do(t, c, http.MethodGet, e.api.URL+"/api/v1/vocab/due")
	wantStatus(t, resp, http.StatusOK)
	var body struct{ Cards []vocabCard }
	if err := json.Unmarshal(resp.body, &body); err != nil {
		t.Fatalf("decode due cards: %v", err)
	}
	return body.Cards
}

func (e *testEnv) review(t *testing.T, c *http.Client, cardID int64, rating int) vocabCard {
	t.Helper()
	resp := e.reviewResp(t, c, cardID, fmt.Sprintf(`{"rating": %d}`, rating))
	wantStatus(t, resp, http.StatusOK)
	var card vocabCard
	if err := json.Unmarshal(resp.body, &card); err != nil {
		t.Fatalf("decode reviewed card: %v", err)
	}
	t.Logf("rated %d at %s → state=%s due=%s (in %s), reps=%d lapses=%d",
		rating, e.clock.Now().Format(time.TimeOnly), card.State, card.Due.Format(time.DateTime),
		card.Due.Sub(e.clock.Now()).Round(time.Minute), card.Reps, card.Lapses)
	return card
}

func (e *testEnv) reviewResp(t *testing.T, c *http.Client, cardID int64, body string) result {
	t.Helper()
	return doJSON(t, c, http.MethodPost, fmt.Sprintf("%s/api/v1/vocab/cards/%d/review", e.api.URL, cardID), body)
}

func containsCard(cards []vocabCard, id int64) bool {
	for _, c := range cards {
		if c.ID == id {
			return true
		}
	}
	return false
}

func userCardCount(t *testing.T, userID int64) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM cards WHERE user_id = $1`, userID).Scan(&n); err != nil {
		t.Fatalf("count cards: %v", err)
	}
	return n
}

// TestVocabSchedule follows one learner through two days of reviews.
func TestVocabSchedule(t *testing.T) {
	env := newTestEnv(t)
	c := env.browser(t)
	env.signIn(t, c, map[string]any{"sub": "sub-" + t.Name(), "email": "vocab@example.com"})
	me := env.me(t, c)

	day1 := time.Date(2026, 12, 14, 8, 0, 0, 0, time.UTC)
	env.clock.Set(day1)

	// Day 1: the first NewPerDay words arrive as New cards, in NGSL order.
	cards := env.dueCards(t, c)
	if len(cards) != vocab.NewPerDay {
		t.Fatalf("day 1: got %d due cards, want %d new ones", len(cards), vocab.NewPerDay)
	}
	if cards[0].Word.Lemma != "the" || cards[0].Word.MeaningVi == "" {
		t.Errorf("first card = %+v, want the NGSL #1 word \"the\" with its meaning", cards[0].Word)
	}
	for _, card := range cards {
		if card.State != "new" || card.Reps != 0 || card.Due.After(day1) {
			t.Fatalf("card %+v: want a New card with no reviews, due now", card)
		}
	}
	// Asking again the same day does not introduce more words.
	if again := env.dueCards(t, c); len(again) != vocab.NewPerDay {
		t.Errorf("day 1, second fetch: got %d due cards, want still %d", len(again), vocab.NewPerDay)
	}

	// New word, rated Good: it moves to a learning step, minutes away.
	word := cards[0].ID
	first := env.review(t, c, word, 3)
	if first.State != "learning" || first.Reps != 1 || !first.Due.After(day1) {
		t.Fatalf("after first Good: %+v, want learning, reps 1, due later than now", first)
	}
	if containsCard(env.dueCards(t, c), word) {
		t.Error("a card that was just reviewed must not be due again right away")
	}

	// When the learning step is over, Good again graduates it: due in days.
	env.clock.Set(first.Due)
	if !containsCard(env.dueCards(t, c), word) {
		t.Fatal("card is not due again at its due time")
	}
	second := env.review(t, c, word, 3)
	if second.State != "review" || !second.Due.After(first.Due) || second.Due.Sub(first.Due) < 24*time.Hour {
		t.Fatalf("after second Good: %+v, want review state, due at least a day after %s", second, first.Due)
	}

	// On its due day the learner has forgotten it: Again brings it back
	// within minutes (relearning) and counts a lapse.
	env.clock.Set(second.Due)
	forgotten := env.review(t, c, word, 1)
	if forgotten.State != "relearning" || forgotten.Lapses != 1 {
		t.Errorf("after Again: %+v, want relearning with 1 lapse", forgotten)
	}
	if soon := forgotten.Due.Sub(second.Due); soon <= 0 || soon > 10*time.Minute {
		t.Errorf("after Again: due in %s, want within 10 minutes", soon)
	}

	// A new word rated Again comes back within minutes too.
	env.clock.Set(day1)
	other := env.review(t, c, cards[1].ID, 1)
	if other.State != "learning" || other.Due.Sub(day1) > 10*time.Minute {
		t.Errorf("new card after Again: %+v, want learning, due within 10 minutes", other)
	}

	var logs int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM review_logs WHERE card_id = $1`, word).Scan(&logs); err != nil {
		t.Fatalf("count review logs: %v", err)
	}
	if logs != 3 {
		t.Errorf("review_logs for the card = %d, want 3", logs)
	}

	// A later day only tops the New cards back up to NewPerDay: two of the
	// first 20 were reviewed, so two new words arrive (22 cards in total).
	env.clock.Set(second.Due)
	env.dueCards(t, c)
	env.dueCards(t, c)
	if n := userCardCount(t, me.ID); n != 22 {
		t.Errorf("cards after day 2 = %d, want 22", n)
	}
}

// TestVocabNewWordsDayStartsAtLocalMidnight: the daily limit resets at
// midnight in the user's timezone (default Asia/Ho_Chi_Minh, UTC+7), which is
// 17:00 UTC, not at midnight UTC.
func TestVocabNewWordsDayStartsAtLocalMidnight(t *testing.T) {
	env := newTestEnv(t)
	c := env.browser(t)
	env.signIn(t, c, map[string]any{"sub": "sub-" + t.Name()})
	me := env.me(t, c)

	// 23:59 on Dec 14 in Hanoi: the day's 20 new words, all reviewed at once.
	env.clock.Set(time.Date(2026, 12, 14, 16, 59, 0, 0, time.UTC))
	for _, card := range env.dueCards(t, c) {
		env.review(t, c, card.ID, 3)
	}
	// Nothing is New any more, but today's 20 are used up.
	env.dueCards(t, c)
	if n := userCardCount(t, me.ID); n != vocab.NewPerDay {
		t.Fatalf("cards at 23:59 local = %d, want %d", n, vocab.NewPerDay)
	}

	// 00:00 on Dec 15 in Hanoi (still Dec 14 in UTC): a new day, so the
	// remaining 10 sample words arrive.
	env.clock.Set(time.Date(2026, 12, 14, 17, 0, 0, 0, time.UTC))
	env.dueCards(t, c)
	if n := userCardCount(t, me.ID); n != 30 {
		t.Errorf("cards at 00:00 local = %d, want all 30 sample words", n)
	}
}

// TestVocabSkippedDayDoesNotPileUpNewCards: unreviewed New cards count
// against the limit, so coming back after a skipped day still shows 20 new
// words, not 40.
func TestVocabSkippedDayDoesNotPileUpNewCards(t *testing.T) {
	env := newTestEnv(t)
	c := env.browser(t)
	env.signIn(t, c, map[string]any{"sub": "sub-" + t.Name()})
	me := env.me(t, c)

	day1 := time.Date(2026, 12, 14, 2, 0, 0, 0, time.UTC) // 09:00 in Hanoi
	env.clock.Set(day1)
	if n := len(env.dueCards(t, c)); n != vocab.NewPerDay {
		t.Fatalf("day 1: got %d due cards, want %d", n, vocab.NewPerDay)
	}

	// Day 2 is skipped; on day 3 the 20 unreviewed cards are all still New.
	env.clock.Set(day1.AddDate(0, 0, 2))
	cards := env.dueCards(t, c)
	if n := userCardCount(t, me.ID); n != vocab.NewPerDay || len(cards) != vocab.NewPerDay {
		t.Fatalf("day 3: %d cards, %d due, want %d of each", n, len(cards), vocab.NewPerDay)
	}

	// Reviewing 5 of them frees 5 slots, filled on the next fetch.
	for _, card := range cards[:5] {
		env.review(t, c, card.ID, 3)
	}
	env.dueCards(t, c)
	if n := userCardCount(t, me.ID); n != vocab.NewPerDay+5 {
		t.Errorf("day 3 after 5 reviews: %d cards, want %d", n, vocab.NewPerDay+5)
	}
}

func TestVocabReviewRejects(t *testing.T) {
	env := newTestEnv(t)
	owner := env.browser(t)
	env.signIn(t, owner, map[string]any{"sub": "sub-" + t.Name() + "-owner"})
	card := env.dueCards(t, owner)[0]

	stranger := env.browser(t)
	env.signIn(t, stranger, map[string]any{"sub": "sub-" + t.Name() + "-stranger"})

	tests := []struct {
		name     string
		c        *http.Client
		cardID   int64
		body     string
		want     int
		wantCode string
	}{
		{"rating above 4", owner, card.ID, `{"rating": 5}`, http.StatusBadRequest, "invalid_request"},
		{"rating 0", owner, card.ID, `{"rating": 0}`, http.StatusBadRequest, "invalid_request"},
		{"missing rating", owner, card.ID, `{}`, http.StatusBadRequest, "invalid_request"},
		{"unknown card", owner, 1 << 40, `{"rating": 3}`, http.StatusNotFound, "not_found"},
		{"another user's card", stranger, card.ID, `{"rating": 3}`, http.StatusNotFound, "not_found"},
		{"signed out", env.api.Client(), card.ID, `{"rating": 3}`, http.StatusUnauthorized, "unauthenticated"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := env.reviewResp(t, tt.c, tt.cardID, tt.body)
			wantStatus(t, resp, tt.want)
			wantErrorCode(t, resp.body, tt.wantCode)
		})
	}

	// None of the rejected requests touched the card.
	var reps int64
	if err := pool.QueryRow(t.Context(), `SELECT reps FROM cards WHERE id = $1`, card.ID).Scan(&reps); err != nil {
		t.Fatalf("read card: %v", err)
	}
	if reps != 0 {
		t.Errorf("card reps = %d after rejected reviews, want 0", reps)
	}
}

// TestSeedIsIdempotent re-runs the seed (TestMain already ran it once).
func TestSeedIsIdempotent(t *testing.T) {
	if err := seedVocab(t.Context()); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM words`).Scan(&n); err != nil {
		t.Fatalf("count words: %v", err)
	}
	if n != 30 {
		t.Errorf("words = %d after seeding twice, want 30", n)
	}

	if err := seedGrammar(t.Context()); err != nil {
		t.Fatal(err)
	}
	var topics, questions int
	err := pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM grammar_topics), (SELECT count(*) FROM questions)`).
		Scan(&topics, &questions)
	if err != nil {
		t.Fatalf("count grammar: %v", err)
	}
	if topics != 3 || questions != 24 {
		t.Errorf("grammar after seeding twice: %d topics, %d questions, want 3 and 24", topics, questions)
	}
}
