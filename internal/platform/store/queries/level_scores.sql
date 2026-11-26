-- name: ListLevelScores :many
SELECT * FROM level_scores
WHERE user_id = @user_id AND language = @language
ORDER BY level;

-- name: GetLevelScore :one
SELECT * FROM level_scores
WHERE user_id = @user_id AND language = @language AND level = @level;

-- name: RecordLevelScore :one
-- Counts the attempt and keeps the better of the stored and the new move:
-- the higher score, of equal scores the one played first.
INSERT INTO level_scores (user_id, language, level, score, placements, created_at, updated_at, played_at, changed_at)
VALUES (@user_id, @language, @level, @score, @placements, @now, @now, @played_at, @now)
ON CONFLICT (user_id, language, level) DO UPDATE
SET attempts   = level_scores.attempts + 1,
    score      = MAX(level_scores.score, excluded.score),
    placements = CASE WHEN excluded.score > level_scores.score
                        OR (excluded.score = level_scores.score AND excluded.played_at < level_scores.played_at)
                      THEN excluded.placements ELSE level_scores.placements END,
    played_at  = CASE WHEN excluded.score > level_scores.score
                        OR (excluded.score = level_scores.score AND excluded.played_at < level_scores.played_at)
                      THEN excluded.played_at ELSE level_scores.played_at END,
    updated_at = CASE WHEN excluded.score > level_scores.score
                        OR (excluded.score = level_scores.score AND excluded.played_at < level_scores.played_at)
                      THEN excluded.updated_at ELSE level_scores.updated_at END,
    changed_at = excluded.changed_at
RETURNING *;

-- name: ListLevelScoresChangedSince :many
-- The scores of a user in every language that changed after a point in time,
-- oldest change first.
SELECT * FROM level_scores
WHERE user_id = @user_id AND changed_at > @since
ORDER BY changed_at, language, level
LIMIT @max;

-- name: CreateLevelAttempt :execrows
-- Remembers a synced attempt. Affects no row when it was synced before.
INSERT INTO level_attempts (attempt_id, user_id, language, level, score, played_at, received_at)
VALUES (@attempt_id, @user_id, @language, @level, @score, @played_at, @received_at)
ON CONFLICT (attempt_id) DO NOTHING;

-- name: ListLevelLeaderboard :many
-- The best moves of a user and their accepted friends in a level, best
-- first. Of equal scores the one played earlier comes first.
SELECT sqlc.embed(s), sqlc.embed(u)
FROM level_scores s
JOIN users u ON u.id = s.user_id
WHERE s.language = @language AND s.level = @level
  AND (s.user_id = @user_id OR s.user_id IN (
    SELECT CASE WHEN f.user_low = @user_id THEN f.user_high ELSE f.user_low END
    FROM friendships f
    WHERE (f.user_low = @user_id OR f.user_high = @user_id) AND f.status = 'accepted'
  ))
ORDER BY s.score DESC, s.played_at, u.id;

-- name: SetLevelScoreRewardedMedal :exec
UPDATE level_scores SET rewarded_medal = @rewarded_medal
WHERE user_id = @user_id AND language = @language AND level = @level;

-- name: ListUnrewardedLevelScores :many
-- Scores recorded before coins existed, not paid out yet.
SELECT * FROM level_scores
WHERE rewarded_medal IS NULL
ORDER BY user_id, language, level
LIMIT @max;
