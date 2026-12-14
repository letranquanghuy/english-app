// Package grammar serves grammar lessons and exercises.
//
// Questions are sent without their answers; an answer is graded here, saved
// as an attempt, and only then is the correct answer revealed. A user's
// accuracy on a topic is the share of the questions they answered whose
// latest answer is correct.
package grammar

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/letranquanghuy/english-app/backend/internal/api"
	"github.com/letranquanghuy/english-app/backend/internal/auth"
	"github.com/letranquanghuy/english-app/backend/internal/db"
)

// Question kinds, as stored in questions.kind.
const (
	KindMCQ  = "mcq"
	KindFill = "fill"
)

// itemType marks grammar questions in the attempts table.
const itemType = "grammar_question"

// Handler serves the grammar endpoints of the API.
type Handler struct {
	pool *pgxpool.Pool
}

// New returns a Handler.
func New(pool *pgxpool.Pool) *Handler {
	return &Handler{pool: pool}
}

// ListGrammarTopics lists topics with the user's accuracy on each.
func (h *Handler) ListGrammarTopics(ctx context.Context, _ api.ListGrammarTopicsRequestObject) (api.ListGrammarTopicsResponseObject, error) {
	user, ok := auth.UserFromContext(ctx)
	if !ok {
		return api.ListGrammarTopics401JSONResponse{ErrorJSONResponse: unauthenticated()}, nil
	}
	rows, err := db.New(h.pool).ListGrammarTopicsWithStats(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("list topics: %w", err)
	}
	topics := make([]api.GrammarTopicSummary, 0, len(rows))
	for _, r := range rows {
		t := api.GrammarTopicSummary{
			Slug:          r.Slug,
			Title:         r.Title,
			QuestionCount: r.QuestionCount,
			AnsweredCount: r.AnsweredCount,
			CorrectCount:  r.CorrectCount,
		}
		if r.AnsweredCount > 0 {
			acc := float64(r.CorrectCount) / float64(r.AnsweredCount)
			t.Accuracy = &acc
		}
		topics = append(topics, t)
	}
	return api.ListGrammarTopics200JSONResponse{Topics: topics}, nil
}

// GetGrammarTopic returns a topic's lesson and its questions, without answers.
func (h *Handler) GetGrammarTopic(ctx context.Context, req api.GetGrammarTopicRequestObject) (api.GetGrammarTopicResponseObject, error) {
	if _, ok := auth.UserFromContext(ctx); !ok {
		return api.GetGrammarTopic401JSONResponse{ErrorJSONResponse: unauthenticated()}, nil
	}
	q := db.New(h.pool)
	topic, err := q.GetGrammarTopic(ctx, req.Slug)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.GetGrammarTopic404JSONResponse(apiError("not_found", "Topic not found.")), nil
	}
	if err != nil {
		return nil, fmt.Errorf("get topic: %w", err)
	}
	rows, err := q.ListTopicQuestions(ctx, topic.ID)
	if err != nil {
		return nil, fmt.Errorf("list questions: %w", err)
	}
	questions := make([]api.GrammarQuestion, 0, len(rows))
	for _, r := range rows {
		gq := api.GrammarQuestion{Id: r.ID, Kind: api.GrammarQuestionKind(r.Kind), Prompt: r.Prompt}
		if r.Kind == KindMCQ {
			gq.Options = &r.Options
		}
		questions = append(questions, gq)
	}
	return api.GetGrammarTopic200JSONResponse{
		Slug:      topic.Slug,
		Title:     topic.Title,
		LessonMd:  topic.LessonMd,
		Questions: questions,
	}, nil
}

// AnswerGrammarQuestion grades an answer, saves the attempt and reveals the
// correct answer with its explanation.
func (h *Handler) AnswerGrammarQuestion(ctx context.Context, req api.AnswerGrammarQuestionRequestObject) (api.AnswerGrammarQuestionResponseObject, error) {
	user, ok := auth.UserFromContext(ctx)
	if !ok {
		return api.AnswerGrammarQuestion401JSONResponse(unauthenticated()), nil
	}
	q := db.New(h.pool)
	question, err := q.GetPublishedQuestion(ctx, req.Id)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.AnswerGrammarQuestion404JSONResponse(apiError("not_found", "Question not found.")), nil
	}
	if err != nil {
		return nil, fmt.Errorf("get question: %w", err)
	}
	answer := req.Body.Answer
	if question.Kind == KindMCQ && !slices.Contains(question.Options, answer) {
		return api.AnswerGrammarQuestion400JSONResponse{
			ErrorJSONResponse: apiError("invalid_request", "answer must be one of the options"),
		}, nil
	}
	correct := Grade(question, answer)
	err = q.CreateAttempt(ctx, db.CreateAttemptParams{
		UserID:     user.ID,
		ItemType:   itemType,
		ItemID:     question.ID,
		UserAnswer: answer,
		IsCorrect:  correct,
	})
	if err != nil {
		return nil, fmt.Errorf("create attempt: %w", err)
	}
	return api.AnswerGrammarQuestion200JSONResponse{
		Correct:       correct,
		CorrectAnswer: question.Answer,
		Explanation:   question.Explanation,
	}, nil
}

// Grade reports whether answer is right. Multiple choice: exactly the right
// option. Fill in the blank: the answer or one of its alternatives, ignoring
// surrounding spaces, letter case and curly vs straight apostrophes (phone
// keyboards type ’).
func Grade(q db.Question, answer string) bool {
	if q.Kind == KindMCQ {
		return answer == q.Answer
	}
	given := normalizeFill(answer)
	for _, accepted := range append([]string{q.Answer}, q.Alternatives...) {
		if given == normalizeFill(accepted) {
			return true
		}
	}
	return false
}

func normalizeFill(s string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(s), "’", "'"))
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
