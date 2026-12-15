package server_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

type dictationItem struct {
	ID    int64  `json:"id"`
	Level int    `json:"level"`
	Text  string `json:"text"`
}

type dictationLevel struct {
	Level        int   `json:"level"`
	ItemCount    int64 `json:"itemCount"`
	CorrectCount int64 `json:"correctCount"`
}

type dictationNext struct {
	Item   *dictationItem   `json:"item"`
	Levels []dictationLevel `json:"levels"`
}

type dictationResult struct {
	Correct bool   `json:"correct"`
	Text    string `json:"text"`
}

// dictationKeys are the sample sentences in content/dictation/, by level.
var dictationKeys = map[int][]string{
	1: keys("dictation-1-", 7),
	2: keys("dictation-2-", 7),
	3: keys("dictation-3-", 6),
}

func keys(prefix string, n int) []string {
	var ks []string
	for i := 1; i <= n; i++ {
		ks = append(ks, fmt.Sprintf("%s%02d", prefix, i))
	}
	return ks
}

// dictationItemByKey reads a sentence straight from the database.
func dictationItemByKey(t *testing.T, key string) dictationItem {
	t.Helper()
	var it dictationItem
	err := pool.QueryRow(t.Context(), `SELECT id, level, text FROM dictation_items WHERE key = $1`, key).
		Scan(&it.ID, &it.Level, &it.Text)
	if err != nil {
		t.Fatalf("dictation item %s: %v", key, err)
	}
	return it
}

func (e *testEnv) dictationNext(t *testing.T, c *http.Client, query string) dictationNext {
	t.Helper()
	resp := do(t, c, http.MethodGet, e.api.URL+"/api/v1/dictation/next"+query)
	wantStatus(t, resp, http.StatusOK)
	var n dictationNext
	if err := json.Unmarshal(resp.body, &n); err != nil {
		t.Fatalf("decode next: %v", err)
	}
	return n
}

func (e *testEnv) dictationAnswerResp(t *testing.T, c *http.Client, id int64, body string) result {
	t.Helper()
	return doJSON(t, c, http.MethodPost, fmt.Sprintf("%s/api/v1/dictation/items/%d/answer", e.api.URL, id), body)
}

func (e *testEnv) dictate(t *testing.T, c *http.Client, key, answer string) dictationResult {
	t.Helper()
	body, err := json.Marshal(map[string]string{"answer": answer})
	if err != nil {
		t.Fatal(err)
	}
	resp := e.dictationAnswerResp(t, c, dictationItemByKey(t, key).ID, string(body))
	wantStatus(t, resp, http.StatusOK)
	var r dictationResult
	if err := json.Unmarshal(resp.body, &r); err != nil {
		t.Fatalf("decode result: %v", err)
	}
	return r
}

// wantNext checks the key of the next sentence ("" for none).
func wantNext(t *testing.T, n dictationNext, key string) {
	t.Helper()
	if key == "" {
		if n.Item != nil {
			t.Fatalf("next = %+v, want none", *n.Item)
		}
		return
	}
	want := dictationItemByKey(t, key)
	if n.Item == nil || *n.Item != want {
		t.Fatalf("next = %+v, want %s %+v", n.Item, key, want)
	}
}

func TestDictationGrading(t *testing.T) {
	env := newTestEnv(t)
	c := env.browser(t)
	env.signIn(t, c, map[string]any{"sub": "sub-" + t.Name()})
	me := env.me(t, c)

	// dictation-1-05: "It's very cold today."
	// dictation-2-07: "Tom's brother is taller than him."
	// dictation-3-01: "If it rains tomorrow, we will stay at home and watch a film."
	tests := []struct {
		name, key, answer string
		correct           bool
	}{
		{"exact", "dictation-1-05", "It's very cold today.", true},
		{"case and missing full stop", "dictation-1-05", "it's VERY cold Today", true},
		{"extra spaces", "dictation-1-05", "  It's   very\tcold  today .  ", true},
		{"curly apostrophe", "dictation-1-05", "It’s very cold today.", true},
		{"other punctuation", "dictation-1-05", "It's, very cold today!?", true},
		{"quotes around it", "dictation-1-05", "“It's very cold today.”", true},
		{"single quotes around it", "dictation-1-05", "‘It’s very cold today’", true},
		{"apostrophe left out", "dictation-1-05", "Its very cold today.", false},
		{"wrong word", "dictation-1-05", "It's very old today.", false},
		{"missing word", "dictation-1-05", "It's cold today.", false},
		{"extra word", "dictation-1-05", "It's very very cold today.", false},
		{"word order", "dictation-1-05", "It's cold very today.", false},
		{"empty", "dictation-1-05", "", false},
		{"possessive", "dictation-2-07", "toms brother is taller than him", false},
		{"possessive curly", "dictation-2-07", "Tom’s brother is taller than him", true},
		{"comma left out", "dictation-3-01", "if it rains tomorrow we will stay at home and watch a film", true},
		{"one word wrong in a long one", "dictation-3-01", "If it rains tomorrow, we will stay at home and watch the film.", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := dictationItemByKey(t, tt.key)
			got := env.dictate(t, c, tt.key, tt.answer)
			if got.Correct != tt.correct || got.Text != want.Text {
				t.Errorf("answer %q to %q: %+v, want correct = %v and the sentence", tt.answer, want.Text, got, tt.correct)
			}
			// The attempt is saved with the answer exactly as typed.
			var answer string
			var isCorrect bool
			err := pool.QueryRow(t.Context(), `
				SELECT user_answer, is_correct FROM attempts
				WHERE user_id = $1 AND item_type = 'dictation_item' AND item_id = $2
				ORDER BY id DESC LIMIT 1`, me.ID, want.ID).Scan(&answer, &isCorrect)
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

// TestDictationNext: the next sentence is one this user has never typed
// correctly, lowest level first, untried before retried.
func TestDictationNext(t *testing.T) {
	env := newTestEnv(t)
	alice := env.browser(t)
	env.signIn(t, alice, map[string]any{"sub": "sub-" + t.Name() + "-alice"})
	bob := env.browser(t)
	env.signIn(t, bob, map[string]any{"sub": "sub-" + t.Name() + "-bob"})

	// Bob's answers never change what Alice gets.
	env.dictate(t, bob, "dictation-1-01", dictationItemByKey(t, "dictation-1-01").Text)

	n := env.dictationNext(t, alice, "")
	wantNext(t, n, "dictation-1-01")
	wantLevels(t, n, [3]int64{0, 0, 0})
	wantNext(t, env.dictationNext(t, alice, "?level=2"), "dictation-2-01")
	wantNext(t, env.dictationNext(t, alice, "?level=3"), "dictation-3-01")

	// Wrong: the sentence moves behind the untried ones.
	env.dictate(t, alice, "dictation-1-01", "I have a hat.")
	wantNext(t, env.dictationNext(t, alice, ""), "dictation-1-02")
	// Right: done with it.
	env.dictate(t, alice, "dictation-1-02", "she is my sister")
	wantNext(t, env.dictationNext(t, alice, ""), "dictation-1-03")
	// Wrong twice on 03: 01 was tried longer ago, so it comes back first
	// once the untried ones are done.
	env.dictate(t, alice, "dictation-1-03", "We like tea.")
	for _, key := range dictationKeys[1][3:] {
		wantNext(t, env.dictationNext(t, alice, ""), key)
		env.dictate(t, alice, key, dictationItemByKey(t, key).Text)
	}
	n = env.dictationNext(t, alice, "")
	wantNext(t, n, "dictation-1-01")
	wantLevels(t, n, [3]int64{5, 0, 0})
	env.dictate(t, alice, "dictation-1-01", "I have a cat")
	wantNext(t, env.dictationNext(t, alice, ""), "dictation-1-03")
	// A right answer after a wrong one counts.
	env.dictate(t, alice, "dictation-1-03", "We like green tea")

	// Level 1 done: no level → level 2; level 1 → none left.
	n = env.dictationNext(t, alice, "")
	wantNext(t, n, "dictation-2-01")
	wantLevels(t, n, [3]int64{7, 0, 0})
	wantNext(t, env.dictationNext(t, alice, "?level=1"), "")

	// Everything done: no sentence at all.
	for _, key := range append(dictationKeys[2], dictationKeys[3]...) {
		env.dictate(t, alice, key, dictationItemByKey(t, key).Text)
	}
	n = env.dictationNext(t, alice, "")
	wantNext(t, n, "")
	wantLevels(t, n, [3]int64{7, 7, 6})
	// A wrong answer to a sentence already right does not bring it back.
	env.dictate(t, alice, "dictation-2-01", "wrong")
	wantNext(t, env.dictationNext(t, alice, "?level=2"), "")
}

// wantLevels checks the per-level progress: every level, in order, with its
// sample sentence count and the given correct counts.
func wantLevels(t *testing.T, n dictationNext, correct [3]int64) {
	t.Helper()
	var want []dictationLevel
	for i, c := range correct {
		want = append(want, dictationLevel{Level: i + 1, ItemCount: int64(len(dictationKeys[i+1])), CorrectCount: c})
	}
	if fmt.Sprint(n.Levels) != fmt.Sprint(want) {
		t.Errorf("levels = %+v, want %+v", n.Levels, want)
	}
}

func TestDictationRejects(t *testing.T) {
	env := newTestEnv(t)
	c := env.browser(t)
	env.signIn(t, c, map[string]any{"sub": "sub-" + t.Name()})
	me := env.me(t, c)
	id := dictationItemByKey(t, "dictation-1-01").ID

	for _, query := range []string{"?level=0", "?level=4", "?level=one"} {
		resp := do(t, c, http.MethodGet, env.api.URL+"/api/v1/dictation/next"+query)
		wantStatus(t, resp, http.StatusBadRequest)
		wantErrorCode(t, resp.body, "invalid_request")
	}
	resp := do(t, env.api.Client(), http.MethodGet, env.api.URL+"/api/v1/dictation/next")
	wantStatus(t, resp, http.StatusUnauthorized)
	wantErrorCode(t, resp.body, "unauthenticated")

	tests := []struct {
		name     string
		c        *http.Client
		id       int64
		body     string
		want     int
		wantCode string
	}{
		{"missing answer", c, id, `{}`, http.StatusBadRequest, "invalid_request"},
		{"answer too long", c, id, `{"answer": "` + strings.Repeat("a", 501) + `"}`, http.StatusBadRequest, "invalid_request"},
		{"unknown sentence", c, 1 << 40, `{"answer": "x"}`, http.StatusNotFound, "not_found"},
		{"signed out", env.api.Client(), id, `{"answer": "I have a cat."}`, http.StatusUnauthorized, "unauthenticated"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := env.dictationAnswerResp(t, tt.c, tt.id, tt.body)
			wantStatus(t, resp, tt.want)
			wantErrorCode(t, resp.body, tt.wantCode)
		})
	}
	if n := attemptCount(t, me.ID); n != 0 {
		t.Errorf("attempts = %d after rejected answers, want 0", n)
	}
}
