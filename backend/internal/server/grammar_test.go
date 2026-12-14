package server_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"
)

// grammarTopics are the sample topics in content/grammar/, in lesson order.
var grammarTopics = []string{"parts-of-speech", "present-simple", "past-simple"}

type topicSummary struct {
	Slug          string   `json:"slug"`
	Title         string   `json:"title"`
	QuestionCount int64    `json:"questionCount"`
	AnsweredCount int64    `json:"answeredCount"`
	CorrectCount  int64    `json:"correctCount"`
	Accuracy      *float64 `json:"accuracy"`
}

type answerResult struct {
	Correct       bool   `json:"correct"`
	CorrectAnswer string `json:"correctAnswer"`
	Explanation   string `json:"explanation"`
}

func (e *testEnv) grammarTopics(t *testing.T, c *http.Client) map[string]topicSummary {
	t.Helper()
	resp := do(t, c, http.MethodGet, e.api.URL+"/api/v1/grammar/topics")
	wantStatus(t, resp, http.StatusOK)
	var body struct{ Topics []topicSummary }
	if err := json.Unmarshal(resp.body, &body); err != nil {
		t.Fatalf("decode topics: %v", err)
	}
	bySlug := map[string]topicSummary{}
	for _, tp := range body.Topics {
		bySlug[tp.Slug] = tp
	}
	return bySlug
}

func (e *testEnv) answerResp(t *testing.T, c *http.Client, questionID int64, body string) result {
	t.Helper()
	return doJSON(t, c, http.MethodPost, fmt.Sprintf("%s/api/v1/grammar/questions/%d/answer", e.api.URL, questionID), body)
}

func (e *testEnv) answer(t *testing.T, c *http.Client, key, answer string) answerResult {
	t.Helper()
	body, err := json.Marshal(map[string]string{"answer": answer})
	if err != nil {
		t.Fatal(err)
	}
	resp := e.answerResp(t, c, questionID(t, key), string(body))
	wantStatus(t, resp, http.StatusOK)
	var r answerResult
	if err := json.Unmarshal(resp.body, &r); err != nil {
		t.Fatalf("decode answer result: %v", err)
	}
	return r
}

// storedQuestion is a question as the database holds it, answer included.
type storedQuestion struct {
	id                  int64
	answer, explanation string
	alternatives        []string
}

func questionByKey(t *testing.T, key string) storedQuestion {
	t.Helper()
	var q storedQuestion
	err := pool.QueryRow(t.Context(), `SELECT id, answer, explanation, alternatives FROM questions WHERE key = $1`, key).
		Scan(&q.id, &q.answer, &q.explanation, &q.alternatives)
	if err != nil {
		t.Fatalf("question %s: %v", key, err)
	}
	return q
}

func questionID(t *testing.T, key string) int64 {
	t.Helper()
	return questionByKey(t, key).id
}

func attemptCount(t *testing.T, userID int64) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM attempts WHERE user_id = $1`, userID).Scan(&n); err != nil {
		t.Fatalf("count attempts: %v", err)
	}
	return n
}

// TestGrammarAnswersNeverSentBeforeSubmitting: the topic list and the topic
// page carry no answer, alternative or explanation.
func TestGrammarAnswersNeverSentBeforeSubmitting(t *testing.T) {
	env := newTestEnv(t)
	c := env.browser(t)
	env.signIn(t, c, map[string]any{"sub": "sub-" + t.Name()})

	listResp := do(t, c, http.MethodGet, env.api.URL+"/api/v1/grammar/topics")
	wantStatus(t, listResp, http.StatusOK)
	var list struct{ Topics []map[string]any }
	if err := json.Unmarshal(listResp.body, &list); err != nil {
		t.Fatalf("decode topics: %v", err)
	}
	var slugs []string
	for _, tp := range list.Topics {
		slugs = append(slugs, tp["slug"].(string))
		wantKeys(t, "topic summary", tp, "slug", "title", "questionCount", "answeredCount", "correctCount", "accuracy")
	}
	if !slices.Equal(slugs, grammarTopics) {
		t.Errorf("topics = %v, want %v in lesson order", slugs, grammarTopics)
	}

	for _, slug := range grammarTopics {
		resp := do(t, c, http.MethodGet, env.api.URL+"/api/v1/grammar/topics/"+slug)
		wantStatus(t, resp, http.StatusOK)
		var topic struct {
			Slug      string
			LessonMd  string
			Questions []map[string]any
		}
		if err := json.Unmarshal(resp.body, &topic); err != nil {
			t.Fatalf("decode topic: %v", err)
		}
		if topic.Slug != slug || topic.LessonMd == "" || len(topic.Questions) != 8 {
			t.Fatalf("%s: slug %q, lesson %d bytes, %d questions; want the lesson and 8 questions",
				slug, topic.Slug, len(topic.LessonMd), len(topic.Questions))
		}
		kinds := map[string]int{}
		for i, q := range topic.Questions {
			kind := q["kind"].(string)
			kinds[kind]++
			if kind == "mcq" {
				wantKeys(t, slug+" mcq", q, "id", "kind", "prompt", "options")
			} else {
				wantKeys(t, slug+" fill", q, "id", "kind", "prompt")
			}
			key := fmt.Sprintf("%s-%02d", slug, i+1)
			stored := questionByKey(t, key)
			if int64(q["id"].(float64)) != stored.id {
				t.Errorf("%s: question %d has id %v, want %s (id %d), in content order", slug, i, q["id"], key, stored.id)
			}
			if strings.Contains(string(resp.body), stored.explanation) {
				t.Errorf("%s: the explanation of %s is in the topic response", slug, key)
			}
			if kind == "fill" {
				raw, _ := json.Marshal(q)
				for _, a := range append([]string{stored.answer}, stored.alternatives...) {
					if strings.Contains(strings.ToLower(string(raw)), strings.ToLower(a)) {
						t.Errorf("%s: fill question %s reveals its answer %q: %s", slug, key, a, raw)
					}
				}
			}
		}
		if kinds["mcq"] == 0 || kinds["fill"] == 0 {
			t.Errorf("%s: kinds %v, want a mix of mcq and fill", slug, kinds)
		}
	}

	resp := do(t, c, http.MethodGet, env.api.URL+"/api/v1/grammar/topics/no-such-topic")
	wantStatus(t, resp, http.StatusNotFound)
	wantErrorCode(t, resp.body, "not_found")

	for _, path := range []string{"/api/v1/grammar/topics", "/api/v1/grammar/topics/present-simple"} {
		resp := do(t, env.api.Client(), http.MethodGet, env.api.URL+path)
		wantStatus(t, resp, http.StatusUnauthorized)
		wantErrorCode(t, resp.body, "unauthenticated")
	}
}

// wantKeys checks that obj has exactly the given keys.
func wantKeys(t *testing.T, what string, obj map[string]any, keys ...string) {
	t.Helper()
	got := slices.Sorted(maps.Keys(obj))
	slices.Sort(keys)
	if !slices.Equal(got, keys) {
		t.Errorf("%s has keys %v, want exactly %v", what, got, keys)
	}
}

func TestGrammarGrading(t *testing.T) {
	env := newTestEnv(t)
	c := env.browser(t)
	env.signIn(t, c, map[string]any{"sub": "sub-" + t.Name()})
	me := env.me(t, c)

	tests := []struct {
		name, key, answer string
		correct           bool
	}{
		{"mcq right option", "present-simple-02", "drinks", true},
		{"mcq wrong option", "present-simple-02", "drink", false},
		{"fill exact", "present-simple-01", "goes", true},
		{"fill ignores spaces and case", "present-simple-01", "  GoES \t", true},
		{"fill wrong", "present-simple-01", "go", false},
		{"fill canonical answer", "present-simple-05", "don't like", true},
		{"fill alternative", "present-simple-05", "Do Not Like", true},
		{"fill curly apostrophe", "present-simple-05", "don’t like", true},
		{"fill partial answer", "present-simple-05", "don't", false},
		{"fill capitalised answer typed lowercase", "parts-of-speech-07", "we", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := questionByKey(t, tt.key)
			got := env.answer(t, c, tt.key, tt.answer)
			if got.Correct != tt.correct {
				t.Errorf("answer %q to %s: correct = %v, want %v", tt.answer, tt.key, got.Correct, tt.correct)
			}
			if got.CorrectAnswer != want.answer || got.Explanation != want.explanation {
				t.Errorf("result %+v, want the correct answer %q and its explanation", got, want.answer)
			}
			// The attempt is saved with the answer exactly as typed.
			var answer string
			var isCorrect bool
			err := pool.QueryRow(t.Context(), `
				SELECT user_answer, is_correct FROM attempts
				WHERE user_id = $1 AND item_type = 'grammar_question' AND item_id = $2
				ORDER BY id DESC LIMIT 1`, me.ID, want.id).Scan(&answer, &isCorrect)
			if err != nil {
				t.Fatalf("read attempt: %v", err)
			}
			if answer != tt.answer || isCorrect != tt.correct {
				t.Errorf("saved attempt (%q, %v), want (%q, %v)", answer, isCorrect, tt.answer, tt.correct)
			}
		})
	}
	if n := attemptCount(t, me.ID); n != len(tests) {
		t.Errorf("attempts = %d, want one per answer (%d)", n, len(tests))
	}
}

func TestGrammarAnswerRejects(t *testing.T) {
	env := newTestEnv(t)
	c := env.browser(t)
	env.signIn(t, c, map[string]any{"sub": "sub-" + t.Name()})
	me := env.me(t, c)
	mcq := questionID(t, "present-simple-02")

	tests := []struct {
		name     string
		c        *http.Client
		id       int64
		body     string
		want     int
		wantCode string
	}{
		{"mcq answer not an option", c, mcq, `{"answer": "drinkss"}`, http.StatusBadRequest, "invalid_request"},
		{"missing answer", c, mcq, `{}`, http.StatusBadRequest, "invalid_request"},
		{"answer too long", c, mcq, `{"answer": "` + strings.Repeat("a", 201) + `"}`, http.StatusBadRequest, "invalid_request"},
		{"unknown question", c, 1 << 40, `{"answer": "x"}`, http.StatusNotFound, "not_found"},
		{"signed out", env.api.Client(), mcq, `{"answer": "drinks"}`, http.StatusUnauthorized, "unauthenticated"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := env.answerResp(t, tt.c, tt.id, tt.body)
			wantStatus(t, resp, tt.want)
			wantErrorCode(t, resp.body, tt.wantCode)
		})
	}
	if n := attemptCount(t, me.ID); n != 0 {
		t.Errorf("attempts = %d after rejected answers, want 0", n)
	}
}

// TestGrammarAccuracyPerTopic: accuracy uses this user's latest answer to
// each question of the topic, and never another user's answers.
func TestGrammarAccuracyPerTopic(t *testing.T) {
	env := newTestEnv(t)
	alice := env.browser(t)
	env.signIn(t, alice, map[string]any{"sub": "sub-" + t.Name() + "-alice"})
	bob := env.browser(t)
	env.signIn(t, bob, map[string]any{"sub": "sub-" + t.Name() + "-bob"})

	// Before any answer: counts are zero and accuracy is null.
	for slug, tp := range env.grammarTopics(t, alice) {
		if tp.QuestionCount != 8 || tp.AnsweredCount != 0 || tp.CorrectCount != 0 || tp.Accuracy != nil {
			t.Errorf("%s before any answer: %+v, want 8 questions, none answered, null accuracy", slug, tp)
		}
	}

	// Alice, present simple: 01 wrong then right (counts as right), 03 right
	// then wrong (counts as wrong), 04 wrong.
	env.answer(t, alice, "present-simple-01", "go")
	env.answer(t, alice, "present-simple-01", "goes")
	env.answer(t, alice, "present-simple-03", "watches")
	env.answer(t, alice, "present-simple-03", "watchs")
	env.answer(t, alice, "present-simple-04", "Does")
	// Bob: present simple 0 of 2, past simple 1 of 1.
	env.answer(t, bob, "present-simple-01", "goed")
	env.answer(t, bob, "present-simple-04", "Does")
	env.answer(t, bob, "past-simple-02", "went")

	tests := []struct {
		who               string
		c                 *http.Client
		slug              string
		answered, correct int64
		accuracy          *float64
	}{
		{"alice", alice, "present-simple", 3, 1, ptr(1.0 / 3)},
		{"alice", alice, "past-simple", 0, 0, nil},
		{"alice", alice, "parts-of-speech", 0, 0, nil},
		{"bob", bob, "present-simple", 2, 0, ptr(0.0)},
		{"bob", bob, "past-simple", 1, 1, ptr(1.0)},
		{"bob", bob, "parts-of-speech", 0, 0, nil},
	}
	topics := map[string]map[string]topicSummary{
		"alice": env.grammarTopics(t, alice),
		"bob":   env.grammarTopics(t, bob),
	}
	for _, tt := range tests {
		got := topics[tt.who][tt.slug]
		if got.QuestionCount != 8 || got.AnsweredCount != tt.answered || got.CorrectCount != tt.correct || !sameAccuracy(got.Accuracy, tt.accuracy) {
			t.Errorf("%s / %s: %d of %d answered correct, accuracy %s; want %d of %d, accuracy %s", tt.who, tt.slug,
				got.CorrectCount, got.AnsweredCount, fmtAccuracy(got.Accuracy), tt.correct, tt.answered, fmtAccuracy(tt.accuracy))
		}
	}
}

func ptr[T any](v T) *T { return &v }

func sameAccuracy(a, b *float64) bool {
	if a == nil || b == nil {
		return a == b
	}
	return fmt.Sprintf("%.6f", *a) == fmt.Sprintf("%.6f", *b)
}

func fmtAccuracy(a *float64) string {
	if a == nil {
		return "null"
	}
	return fmt.Sprintf("%.3f", *a)
}
