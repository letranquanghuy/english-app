-- name: UpsertGrammarTopic :one
INSERT INTO grammar_topics (slug, title, lesson_md, sort_order)
VALUES (@slug, @title, @lesson_md, @sort_order)
ON CONFLICT (slug) DO UPDATE
SET title      = EXCLUDED.title,
    lesson_md  = EXCLUDED.lesson_md,
    sort_order = EXCLUDED.sort_order
RETURNING id;

-- name: UpsertQuestion :exec
INSERT INTO questions (key, topic_id, sort_order, kind, prompt, options, answer, alternatives, explanation)
VALUES (@key, @topic_id, @sort_order, @kind, @prompt, @options, @answer, @alternatives, @explanation)
ON CONFLICT (key) DO UPDATE
SET topic_id     = EXCLUDED.topic_id,
    sort_order   = EXCLUDED.sort_order,
    kind         = EXCLUDED.kind,
    prompt       = EXCLUDED.prompt,
    options      = EXCLUDED.options,
    answer       = EXCLUDED.answer,
    alternatives = EXCLUDED.alternatives,
    explanation  = EXCLUDED.explanation;

-- name: ListGrammarTopicsWithStats :many
-- Published topics with their published question count and, from this
-- user's latest answer to each question, how many they answered and how many
-- of those are right.
WITH latest AS (
    SELECT DISTINCT ON (item_id) item_id, is_correct
    FROM attempts
    WHERE user_id = @user_id AND item_type = 'grammar_question'
    ORDER BY item_id, id DESC
)
SELECT t.slug,
       t.title,
       count(q.id)                                AS question_count,
       count(l.item_id)                           AS answered_count,
       count(l.item_id) FILTER (WHERE l.is_correct) AS correct_count
FROM grammar_topics t
LEFT JOIN questions q ON q.topic_id = t.id AND q.status = 'published'
LEFT JOIN latest l ON l.item_id = q.id
WHERE t.status = 'published'
GROUP BY t.id
ORDER BY t.sort_order, t.id;

-- name: GetGrammarTopic :one
SELECT id, slug, title, lesson_md
FROM grammar_topics
WHERE slug = @slug AND status = 'published';

-- name: ListTopicQuestions :many
-- Only what is shown before answering: no answer, alternatives or explanation.
SELECT id, kind, prompt, options
FROM questions
WHERE topic_id = @topic_id AND status = 'published'
ORDER BY sort_order, id;

-- name: GetPublishedQuestion :one
SELECT q.*
FROM questions q
JOIN grammar_topics t ON t.id = q.topic_id
WHERE q.id = @id AND q.status = 'published' AND t.status = 'published';

-- name: CreateAttempt :exec
INSERT INTO attempts (user_id, item_type, item_id, user_answer, is_correct)
VALUES (@user_id, @item_type, @item_id, @user_answer, @is_correct);
