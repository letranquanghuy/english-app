package dictation_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/letranquanghuy/english-app/backend/internal/dictation"
)

func TestWords(t *testing.T) {
	tests := []struct {
		in   string
		want []string
	}{
		{"I have a cat.", []string{"i", "have", "a", "cat"}},
		{"  Where   is\tthe\nstation?  ", []string{"where", "is", "the", "station"}},
		{"Don’t say ‘no’!", []string{"don't", "say", "no"}},
		{"It's Tom's book, isn't it?", []string{"it's", "tom's", "book", "isn't", "it"}},
		{"a well-known café", []string{"a", "well", "known", "café"}},
		{`"Yes," she said...`, []string{"yes", "she", "said"}},
		{"!?.,", nil},
		{"", nil},
	}
	for _, tt := range tests {
		if got := dictation.Words(tt.in); !slices.Equal(got, tt.want) {
			t.Errorf("Words(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestReadSeedFileRejects(t *testing.T) {
	tests := []struct {
		name, json, wantErr string
	}{
		{"unknown field", `{"items": [{"key": "k", "level": 1, "text": "Hi.", "typo": 1}]}`, "unknown field"},
		{"no items", `{"items": []}`, "no items"},
		{"missing key", `{"items": [{"level": 1, "text": "Hi."}]}`, "required"},
		{"no words", `{"items": [{"key": "k", "level": 1, "text": "..."}]}`, "required"},
		{"level 0", `{"items": [{"key": "k", "level": 0, "text": "Hi."}]}`, "level must be"},
		{"level 4", `{"items": [{"key": "k", "level": 4, "text": "Hi."}]}`, "level must be"},
		{"digits", `{"items": [{"key": "k", "level": 1, "text": "I have 3 cats."}]}`, "numbers as words"},
		{"duplicate key", `{"items": [{"key": "k", "level": 1, "text": "Hi."}, {"key": "k", "level": 2, "text": "Bye."}]}`, "duplicate key"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := dictation.ReadSeedFile(strings.NewReader(tt.json))
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("err = %v, want one containing %q", err, tt.wantErr)
			}
		})
	}
}
