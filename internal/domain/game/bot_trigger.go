package game

// BotTrigger schedules a bot to take its turn in the given game. It is
// implemented by the bot worker. The game service depends only on this narrow
// port (dependency inversion) so the worker can enqueue work asynchronously
// without the domain importing the worker.
//
// Schedule must never block the caller and must be safe for concurrent use.
type BotTrigger interface {
	Schedule(gameID int64)
}

// noopBotTrigger is used when no bot worker is wired in (e.g. tests, or a
// deployment without bots).
type noopBotTrigger struct{}

func (noopBotTrigger) Schedule(int64) {}
