-- name: ListLevelScores :many
SELECT * FROM level_scores
WHERE user_id = @user_id AND language = @language
ORDER BY level;

-- name: GetLevelScore :one
SELECT * FROM level_scores
WHERE user_id = @user_id AND language = @language AND level = @level;

-- name: RecordLevelScore :one
-- Counts the attempt and keeps the better of the stored and the new move.
INSERT INTO level_scores (user_id, language, level, score, placements, created_at, updated_at)
VALUES (@user_id, @language, @level, @score, @placements, @now, @now)
ON CONFLICT (user_id, language, level) DO UPDATE
SET attempts   = level_scores.attempts + 1,
    score      = MAX(level_scores.score, excluded.score),
    placements = CASE WHEN excluded.score > level_scores.score THEN excluded.placements ELSE level_scores.placements END,
    updated_at = CASE WHEN excluded.score > level_scores.score THEN excluded.updated_at ELSE level_scores.updated_at END
RETURNING *;

-- name: ListLevelLeaderboard :many
-- The best moves of a user and their accepted friends in a level, best
-- first. Of equal scores the one reached earlier comes first.
SELECT sqlc.embed(s), sqlc.embed(u)
FROM level_scores s
JOIN users u ON u.id = s.user_id
WHERE s.language = @language AND s.level = @level
  AND (s.user_id = @user_id OR s.user_id IN (
    SELECT CASE WHEN f.user_low = @user_id THEN f.user_high ELSE f.user_low END
    FROM friendships f
    WHERE (f.user_low = @user_id OR f.user_high = @user_id) AND f.status = 'accepted'
  ))
ORDER BY s.score DESC, s.updated_at, u.id;
