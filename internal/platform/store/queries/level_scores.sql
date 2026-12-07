-- name: ListLevelScores :many
SELECT * FROM level_scores
WHERE user_id = @user_id AND language = @language
ORDER BY level;

-- name: GetLevelScore :one
SELECT * FROM level_scores
WHERE user_id = @user_id AND language = @language AND level = @level;

-- name: RecordLevelScore :one
-- Counts the attempt and keeps the better of the stored and the new move:
-- the higher score, of equal scores the one played first. A stored move of
-- another position is replaced as if the level was never played: its
-- attempts start over and medals pay out XP again.
INSERT INTO level_scores (user_id, language, level, position_id, score, placements, created_at, updated_at, played_at, changed_at)
VALUES (@user_id, @language, @level, @position_id, @score, @placements, @now, @now, @played_at, @now)
ON CONFLICT (user_id, language, level) DO UPDATE
SET attempts       = CASE WHEN excluded.position_id <> level_scores.position_id
                          THEN 1 ELSE level_scores.attempts + 1 END,
    score          = CASE WHEN excluded.position_id <> level_scores.position_id
                          THEN excluded.score ELSE MAX(level_scores.score, excluded.score) END,
    placements     = CASE WHEN excluded.position_id <> level_scores.position_id
                            OR excluded.score > level_scores.score
                            OR (excluded.score = level_scores.score AND excluded.played_at < level_scores.played_at)
                          THEN excluded.placements ELSE level_scores.placements END,
    played_at      = CASE WHEN excluded.position_id <> level_scores.position_id
                            OR excluded.score > level_scores.score
                            OR (excluded.score = level_scores.score AND excluded.played_at < level_scores.played_at)
                          THEN excluded.played_at ELSE level_scores.played_at END,
    updated_at     = CASE WHEN excluded.position_id <> level_scores.position_id
                            OR excluded.score > level_scores.score
                            OR (excluded.score = level_scores.score AND excluded.played_at < level_scores.played_at)
                          THEN excluded.updated_at ELSE level_scores.updated_at END,
    rewarded_medal = CASE WHEN excluded.position_id <> level_scores.position_id
                          THEN NULL ELSE level_scores.rewarded_medal END,
    position_id    = excluded.position_id,
    changed_at     = excluded.changed_at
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
INSERT INTO level_attempts (attempt_id, user_id, language, level, position_id, score, played_at, received_at)
VALUES (@attempt_id, @user_id, @language, @level, @position_id, @score, @played_at, @received_at)
ON CONFLICT (attempt_id) DO NOTHING;

-- name: ListLevelLeaderboard :many
-- The best moves of a user and their accepted friends in a level, best
-- first. Of equal scores the one played earlier comes first.
SELECT sqlc.embed(s), sqlc.embed(u)
FROM level_scores s
JOIN users u ON u.id = s.user_id
WHERE s.language = @language AND s.level = @level AND s.position_id = @position_id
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
-- Scores whose medal has not been paid out as XP yet.
SELECT * FROM level_scores
WHERE rewarded_medal IS NULL
ORDER BY user_id, language, level
LIMIT @max;

-- name: ClearLevelPositions :exec
DELETE FROM level_positions;

-- name: SetLevelPosition :exec
-- Remembers the current position of a published level.
INSERT INTO level_positions (language, level, position_id)
VALUES (@language, @level, @position_id)
ON CONFLICT (language, level) DO UPDATE SET position_id = excluded.position_id;

-- name: ListStaleLevelScores :many
-- Scores not played on the current position of their level: recorded before
-- positions were stored (empty position_id) or on a replaced position.
-- Scores of levels that are no longer published are left alone.
SELECT s.* FROM level_scores s
JOIN level_positions p ON p.language = s.language AND p.level = s.level
WHERE s.position_id <> p.position_id
ORDER BY s.user_id, s.language, s.level
LIMIT @max;

-- name: SetLevelScorePosition :exec
UPDATE level_scores SET position_id = @position_id
WHERE user_id = @user_id AND language = @language AND level = @level;

-- name: DeleteLevelScore :exec
DELETE FROM level_scores
WHERE user_id = @user_id AND language = @language AND level = @level;
