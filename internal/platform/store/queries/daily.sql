-- name: RecordDailyScore :one
-- Counts the attempt and keeps the better of the stored and the new move:
-- the higher score, of equal scores the one played first.
INSERT INTO daily_scores (user_id, language, day, score, placements, played_at, changed_at)
VALUES (@user_id, @language, @day, @score, @placements, @played_at, @now)
ON CONFLICT (user_id, language, day) DO UPDATE
SET attempts   = daily_scores.attempts + 1,
    score      = MAX(daily_scores.score, excluded.score),
    placements = CASE WHEN excluded.score > daily_scores.score
                      THEN excluded.placements ELSE daily_scores.placements END,
    played_at  = CASE WHEN excluded.score > daily_scores.score
                      THEN excluded.played_at ELSE daily_scores.played_at END,
    changed_at = excluded.changed_at
RETURNING *;

-- name: GetDailyScore :one
SELECT * FROM daily_scores
WHERE user_id = @user_id AND language = @language AND day = @day;

-- name: ListDailyScoresOfDays :many
-- The scores of a user on some days, in every language.
SELECT * FROM daily_scores
WHERE user_id = @user_id AND day IN (sqlc.slice(days));

-- name: ListDailyDays :many
-- Every day a user played a challenge in any language, oldest first.
SELECT DISTINCT day FROM daily_scores
WHERE user_id = @user_id
ORDER BY day;

-- name: GetDailyStanding :one
-- How many players played a challenge and how many of them have a lower
-- and a higher best score than score.
SELECT CAST(COUNT(*) AS INTEGER) AS players,
       CAST(COALESCE(SUM(CASE WHEN score < @score THEN 1 ELSE 0 END), 0) AS INTEGER) AS lower,
       CAST(COALESCE(SUM(CASE WHEN score > @score THEN 1 ELSE 0 END), 0) AS INTEGER) AS higher
FROM daily_scores
WHERE language = @language AND day = @day;

-- name: ListDailyLeaderboard :many
-- The best moves of a user and their accepted friends in a challenge, best
-- first. Of equal scores the one played earlier comes first.
SELECT sqlc.embed(s), sqlc.embed(u)
FROM daily_scores s
JOIN users u ON u.id = s.user_id
WHERE s.language = @language AND s.day = @day
  AND (s.user_id = @user_id OR s.user_id IN (
    SELECT CASE WHEN f.user_low = @user_id THEN f.user_high ELSE f.user_low END
    FROM friendships f
    WHERE (f.user_low = @user_id OR f.user_high = @user_id) AND f.status = 'accepted'
  ))
ORDER BY s.score DESC, s.played_at, u.id;

-- name: CreateUserReward :execrows
-- Gives a user an item. Affects no row when they own it already.
INSERT INTO user_rewards (user_id, kind, name, source, awarded_at)
VALUES (@user_id, @kind, @name, @source, @awarded_at)
ON CONFLICT (user_id, kind, name) DO NOTHING;

-- name: ListUserRewards :many
SELECT * FROM user_rewards
WHERE user_id = @user_id AND kind = @kind
ORDER BY awarded_at, name;

-- name: ListUnpaidDailyDays :many
-- Days before today on which users played and got no XP yet, oldest first.
SELECT DISTINCT s.user_id, s.day
FROM daily_scores s
LEFT JOIN daily_xp x ON x.user_id = s.user_id AND x.day = s.day
WHERE s.day < @today AND x.user_id IS NULL
ORDER BY s.day, s.user_id
LIMIT @lim;

-- name: ListUnpaidDailyDaysOfUser :many
-- Days before today on which a user played and got no XP yet, oldest first.
SELECT DISTINCT s.day
FROM daily_scores s
LEFT JOIN daily_xp x ON x.user_id = s.user_id AND x.day = s.day
WHERE s.user_id = @user_id AND s.day < @today AND x.user_id IS NULL
ORDER BY s.day;

-- name: CreateDailyXP :execrows
-- Records the XP of a day. Affects no row when the day was paid already.
INSERT INTO daily_xp (user_id, day, language, xp, paid_at)
VALUES (@user_id, @day, @language, @xp, @paid_at)
ON CONFLICT (user_id, day) DO NOTHING;

-- name: ListDailyXPOfDays :many
SELECT * FROM daily_xp
WHERE user_id = @user_id AND day IN (sqlc.slice(days));
