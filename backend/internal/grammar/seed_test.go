package grammar_test

import (
	"strings"
	"testing"

	"github.com/letranquanghuy/english-app/backend/internal/grammar"
)

func TestReadSeedFileRejects(t *testing.T) {
	const topic = `"slug": "t", "title": "T", "sort_order": 1, "lesson_md": "# T"`
	tests := []struct {
		name, json, wantErr string
	}{
		{"unknown field", `{` + topic + `, "questions": [], "typo": 1}`, "unknown field"},
		{"missing lesson", `{"slug": "t", "title": "T", "sort_order": 1, "questions": []}`, "required"},
		{"no questions", `{` + topic + `, "questions": []}`, "no questions"},
		{"bad kind", `{` + topic + `, "questions": [
			{"key": "k", "kind": "essay", "prompt": "p", "answer": "a", "explanation": "e"}]}`, "kind must be"},
		{"mcq answer not an option", `{` + topic + `, "questions": [
			{"key": "k", "kind": "mcq", "prompt": "p", "options": ["a", "b"], "answer": "c", "explanation": "e"}]}`, "not one of the options"},
		{"mcq with one option", `{` + topic + `, "questions": [
			{"key": "k", "kind": "mcq", "prompt": "p", "options": ["a"], "answer": "a", "explanation": "e"}]}`, "at least 2 options"},
		{"fill with options", `{` + topic + `, "questions": [
			{"key": "k", "kind": "fill", "prompt": "p", "options": ["a", "b"], "answer": "a", "explanation": "e"}]}`, "mcq questions only"},
		{"missing explanation", `{` + topic + `, "questions": [
			{"key": "k", "kind": "fill", "prompt": "p", "answer": "a"}]}`, "required"},
		{"duplicate key", `{` + topic + `, "questions": [
			{"key": "k", "kind": "fill", "prompt": "p", "answer": "a", "explanation": "e"},
			{"key": "k", "kind": "fill", "prompt": "q", "answer": "b", "explanation": "e"}]}`, "duplicate key"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := grammar.ReadSeedFile(strings.NewReader(tt.json))
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("err = %v, want one containing %q", err, tt.wantErr)
			}
		})
	}
}
