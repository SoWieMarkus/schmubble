-- name: GetPushSettings :one
SELECT * FROM push_settings WHERE user_id = ?;

-- name: SavePushSettings :exec
INSERT INTO push_settings (user_id, turns, invites, daily, daily_minute, time_zone)
VALUES (@user_id, @turns, @invites, @daily, @daily_minute, @time_zone)
ON CONFLICT (user_id) DO UPDATE
SET turns        = excluded.turns,
    invites      = excluded.invites,
    daily        = excluded.daily,
    daily_minute = excluded.daily_minute,
    time_zone    = excluded.time_zone;

-- name: SavePushTimeZone :exec
-- Also creates the settings of a user who has none yet.
INSERT INTO push_settings (user_id, time_zone)
VALUES (@user_id, @time_zone)
ON CONFLICT (user_id) DO UPDATE SET time_zone = excluded.time_zone;

-- name: CreatePushSubscription :exec
-- A device that logged into another account moves there.
INSERT INTO push_subscriptions (user_id, session_id, kind, endpoint, p256dh, auth, created_at)
VALUES (@user_id, @session_id, @kind, @endpoint, @p256dh, @auth, @now)
ON CONFLICT (endpoint) DO UPDATE
SET user_id    = excluded.user_id,
    session_id = excluded.session_id,
    kind       = excluded.kind,
    p256dh     = excluded.p256dh,
    auth       = excluded.auth,
    created_at = excluded.created_at;

-- name: DeletePushSubscriptionOfSession :exec
DELETE FROM push_subscriptions WHERE session_id = ?;

-- name: DeletePushSubscription :exec
-- Only while it still has the endpoint that turned out to be gone.
DELETE FROM push_subscriptions WHERE id = @id AND endpoint = @endpoint;

-- name: CountPushSubscriptionsOfSession :one
SELECT COUNT(*) FROM push_subscriptions WHERE session_id = ?;

-- name: ListPushSubscriptionsOfUser :many
SELECT p.*
FROM push_subscriptions p
JOIN sessions s ON s.id = p.session_id
WHERE p.user_id = @user_id AND s.expires_at > @now
ORDER BY p.id;

-- name: ListDailyReminders :many
-- Users with a device who want to be reminded and were not yet for today.
SELECT sqlc.embed(ps), u.locale
FROM push_settings ps
JOIN users u ON u.id = ps.user_id
WHERE ps.daily = 1
  AND ps.reminded_day <> @today
  AND EXISTS (SELECT 1 FROM push_subscriptions p WHERE p.user_id = ps.user_id);

-- name: MarkDailyReminded :exec
UPDATE push_settings SET reminded_day = @today WHERE user_id = @user_id;
