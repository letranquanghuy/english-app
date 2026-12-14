-- name: UpsertDictationItem :exec
INSERT INTO dictation_items (key, text, level, sort_order)
VALUES (@key, @text, @level, @sort_order)
ON CONFLICT (key) DO UPDATE
SET text       = EXCLUDED.text,
    level      = EXCLUDED.level,
    sort_order = EXCLUDED.sort_order;

-- name: NextDictationItem :one
-- The next published sentence this user has never typed correctly: lowest
-- level first (or only the given level); within a level, sentences never
-- tried come first, then the one tried longest ago, so a wrong answer is
-- retried after the others rather than straight away.
SELECT i.id, i.level, i.text
FROM dictation_items i
LEFT JOIN LATERAL (
    SELECT bool_or(a.is_correct) AS ever_correct, max(a.id) AS last_attempt_id
    FROM attempts a
    WHERE a.user_id = @user_id AND a.item_type = 'dictation_item' AND a.item_id = i.id
) s ON true
WHERE i.status = 'published'
  AND (sqlc.narg(level)::smallint IS NULL OR i.level = sqlc.narg(level)::smallint)
  AND NOT coalesce(s.ever_correct, false)
ORDER BY i.level, s.last_attempt_id NULLS FIRST, i.sort_order, i.id
LIMIT 1;

-- name: ListDictationLevels :many
-- Published sentences per level, and how many of them this user has typed
-- correctly at least once.
SELECT i.level,
       count(*) AS item_count,
       count(*) FILTER (WHERE EXISTS (
           SELECT 1 FROM attempts a
           WHERE a.user_id = @user_id AND a.item_type = 'dictation_item'
             AND a.item_id = i.id AND a.is_correct
       )) AS correct_count
FROM dictation_items i
WHERE i.status = 'published'
GROUP BY i.level
ORDER BY i.level;

-- name: GetPublishedDictationItem :one
SELECT *
FROM dictation_items
WHERE id = @id AND status = 'published';
