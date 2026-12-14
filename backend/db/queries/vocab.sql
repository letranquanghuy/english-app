-- name: UpsertWord :exec
INSERT INTO words (lemma, pos, ipa, meaning_vi, example_en, example_vi, ngsl_rank)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (lemma) DO UPDATE
SET pos        = EXCLUDED.pos,
    ipa        = EXCLUDED.ipa,
    meaning_vi = EXCLUDED.meaning_vi,
    example_en = EXCLUDED.example_en,
    example_vi = EXCLUDED.example_vi,
    ngsl_rank  = EXCLUDED.ngsl_rank;

-- name: IntroduceNewCards :exec
-- Creates New cards for the next published words this user has not seen,
-- in NGSL order, while both hold:
--   * fewer than daily_limit of their cards were created today, where today
--     starts at midnight in the user's timezone;
--   * fewer than daily_limit of their cards are still New (never reviewed),
--     so skipped days do not pile up unreviewed cards.
-- Uses sqlc.arg() because sqlc fails to rewrite the @name shorthand in this
-- INSERT ... SELECT.
INSERT INTO cards (user_id, word_id, due, created_at)
SELECT sqlc.arg(user_id), w.id, sqlc.arg(now)::timestamptz, sqlc.arg(now)::timestamptz
FROM words w
WHERE w.status = 'published'
  AND NOT EXISTS (SELECT 1 FROM cards c WHERE c.user_id = sqlc.arg(user_id) AND c.word_id = w.id)
ORDER BY w.ngsl_rank
LIMIT GREATEST(0, sqlc.arg(daily_limit)::bigint - (
    SELECT GREATEST(
        count(*) FILTER (WHERE c.created_at >= date_trunc('day', sqlc.arg(now)::timestamptz, u.timezone)),
        count(*) FILTER (WHERE c.state = 0)
    )
    FROM users u
    LEFT JOIN cards c ON c.user_id = u.id
    WHERE u.id = sqlc.arg(user_id)
    GROUP BY u.id
))
ON CONFLICT (user_id, word_id) DO NOTHING;

-- name: ListDueCards :many
SELECT sqlc.embed(cards), sqlc.embed(words)
FROM cards
JOIN words ON words.id = cards.word_id
WHERE cards.user_id = @user_id
  AND cards.due <= @now::timestamptz
  AND words.status = 'published'
ORDER BY cards.due, cards.id
LIMIT @max_cards;

-- name: GetCardForUpdate :one
-- Locks the card so concurrent reviews of the same card apply one after another.
SELECT sqlc.embed(cards), sqlc.embed(words)
FROM cards
JOIN words ON words.id = cards.word_id
WHERE cards.id = @id AND cards.user_id = @user_id
FOR UPDATE OF cards;

-- name: UpdateCardSchedule :exec
UPDATE cards
SET due             = @due,
    stability       = @stability,
    difficulty      = @difficulty,
    scheduled_days  = @scheduled_days,
    reps            = @reps,
    lapses          = @lapses,
    state           = @state,
    remaining_steps = @remaining_steps,
    last_review     = @last_review
WHERE id = @id;

-- name: CreateReviewLog :exec
INSERT INTO review_logs (card_id, rating, state, reviewed_at)
VALUES (@card_id, @rating, @state, @reviewed_at);
