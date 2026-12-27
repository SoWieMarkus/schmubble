package game

import "github.com/SoWieMarkus/gokit/apperr"

// Errors returned by this package. The HTTP layer maps their Kind to a
// status code, the Code strings are part of the API.
var (
	ErrNotFound             = apperr.New(apperr.KindNotFound, "game_not_found", "game does not exist")
	ErrNotWaiting           = apperr.New(apperr.KindConflict, "game_not_waiting", "the game has already started")
	ErrNotInProgress        = apperr.New(apperr.KindConflict, "game_not_in_progress", "the game is not running")
	ErrChanged              = apperr.New(apperr.KindConflict, "game_changed", "the game changed meanwhile, reload it")
	ErrNotAPlayer           = apperr.New(apperr.KindForbidden, "not_a_player", "you do not take part in this game")
	ErrTooManyPlayers       = apperr.New(apperr.KindInvalid, "too_many_players", "a game has at most four players")
	ErrNotEnoughPlayers     = apperr.New(apperr.KindInvalid, "not_enough_players", "a game needs at least one opponent")
	ErrDuplicatePlayer      = apperr.New(apperr.KindInvalid, "duplicate_player", "a player can only be invited once")
	ErrTooManyGames         = apperr.New(apperr.KindConflict, "too_many_games", "you already have the maximum number of active games")
	ErrOpponentTooManyGames = apperr.New(apperr.KindConflict, "opponent_too_many_games", "a friend already has the maximum number of active games")
	ErrInviteNotFriend      = apperr.New(apperr.KindForbidden, "invite_not_friend", "you can only invite friends")
	ErrInviteNotPending     = apperr.New(apperr.KindConflict, "invite_not_pending", "you already answered this invitation")
	ErrCreatorCannotDecline = apperr.New(apperr.KindConflict, "creator_cannot_decline", "the creator cannot decline, cancel the game instead")
	ErrOnlyCreatorCanCancel = apperr.New(apperr.KindForbidden, "only_creator_can_cancel", "only the creator can cancel a game")
	ErrNotYourTurn          = apperr.New(apperr.KindConflict, "not_your_turn", "it is not your turn")
	ErrPlayerInactive       = apperr.New(apperr.KindConflict, "player_inactive", "you are no longer playing in this game")
	ErrExchangeNotPossible  = apperr.New(apperr.KindUnprocessable, "exchange_not_possible", "not enough tiles left in the bag to exchange")
	ErrTileNotInRack        = apperr.New(apperr.KindUnprocessable, "tile_not_in_rack", "a tile is not on your rack")
	ErrNoTilesToExchange    = apperr.New(apperr.KindInvalid, "no_tiles", "choose at least one tile")
	ErrInvalidEmote         = apperr.New(apperr.KindInvalid, "invalid_emote", "this emote does not exist")
	ErrEmoteTooFast         = apperr.New(apperr.KindTooManyRequests, "emote_too_fast", "wait a moment before sending the next emote")
	ErrNotFinished          = apperr.New(apperr.KindConflict, "game_not_finished", "the game can be analyzed once it is over")
	ErrMoveNotFound         = apperr.New(apperr.KindNotFound, "move_not_found", "move does not exist")
	ErrAnalysisUnavailable  = apperr.New(apperr.KindConflict, "analysis_unavailable", "this move cannot be analyzed")
	ErrAssistsOff           = apperr.New(apperr.KindForbidden, "assists_off", "this game was created without assists")
)
