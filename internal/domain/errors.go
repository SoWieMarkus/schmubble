// Package domain holds transport independent business errors.
//
// Services return these errors and the HTTP layer translates their Kind into
// a status code, so no service ever has to know about HTTP. The Code is
// stable and machine readable: the website translates it into the user's
// language.
package domain

import "fmt"

// Kind classifies an error for the transport layer.
type Kind int

const (
	KindInvalid Kind = iota + 1
	KindNotFound
	KindConflict
	KindUnprocessable
	KindUnauthenticated
	KindForbidden
	KindTooManyRequests
)

// Error is a business rule violation with a stable machine readable code.
type Error struct {
	Kind    Kind
	Code    string
	Message string
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Invalid creates a validation error for input that breaks a business rule.
func Invalid(code, message string) *Error {
	return &Error{Kind: KindInvalid, Code: code, Message: message}
}

// Unprocessable creates an error for well formed input the server cannot act on.
func Unprocessable(code, message string) *Error {
	return &Error{Kind: KindUnprocessable, Code: code, Message: message}
}

// Auth and accounts.
var (
	ErrUnauthenticated     = &Error{Kind: KindUnauthenticated, Code: "unauthenticated", Message: "you need to log in first"}
	ErrInvalidCredentials  = &Error{Kind: KindUnauthenticated, Code: "invalid_credentials", Message: "username or password is wrong"}
	ErrWrongPassword       = &Error{Kind: KindForbidden, Code: "wrong_password", Message: "the password is wrong"}
	ErrRegistrationClosed  = &Error{Kind: KindForbidden, Code: "registration_closed", Message: "registration is disabled on this server"}
	ErrCrossOrigin         = &Error{Kind: KindForbidden, Code: "cross_origin", Message: "cross origin requests are not allowed"}
	ErrUsernameTaken       = &Error{Kind: KindConflict, Code: "username_taken", Message: "this username is already taken"}
	ErrSessionNotFound     = &Error{Kind: KindNotFound, Code: "session_not_found", Message: "session does not exist"}
	ErrUserNotFound        = &Error{Kind: KindNotFound, Code: "user_not_found", Message: "user does not exist"}
	ErrUnknownAvatar       = &Error{Kind: KindInvalid, Code: "unknown_avatar", Message: "this avatar does not exist"}
	ErrUnknownSkin         = &Error{Kind: KindInvalid, Code: "unknown_skin", Message: "this skin does not exist"}
	ErrSkinLocked          = &Error{Kind: KindForbidden, Code: "skin_locked", Message: "you have not unlocked this skin yet"}
	ErrTooManyLoginAttempt = &Error{Kind: KindTooManyRequests, Code: "too_many_attempts", Message: "too many attempts, try again in a minute"}
)

// Friends.
var (
	ErrFriendSelf           = &Error{Kind: KindInvalid, Code: "friend_self", Message: "you cannot befriend yourself"}
	ErrAlreadyFriends       = &Error{Kind: KindConflict, Code: "already_friends", Message: "you are already friends"}
	ErrFriendRequestExists  = &Error{Kind: KindConflict, Code: "friend_request_exists", Message: "you already sent a friend request to this user"}
	ErrFriendRequestMissing = &Error{Kind: KindNotFound, Code: "friend_request_not_found", Message: "there is no open friend request from this user"}
	ErrFriendshipNotFound   = &Error{Kind: KindNotFound, Code: "friendship_not_found", Message: "there is no friendship or request with this user"}
)

// Languages.
var (
	ErrLanguageNotFound = &Error{Kind: KindNotFound, Code: "language_not_found", Message: "this language is not supported"}
)

// Games.
var (
	ErrGameNotFound         = &Error{Kind: KindNotFound, Code: "game_not_found", Message: "game does not exist"}
	ErrNotAPlayer           = &Error{Kind: KindForbidden, Code: "not_a_player", Message: "you do not take part in this game"}
	ErrTooManyPlayers       = &Error{Kind: KindInvalid, Code: "too_many_players", Message: "a game has at most four players"}
	ErrNotEnoughPlayers     = &Error{Kind: KindInvalid, Code: "not_enough_players", Message: "a game needs at least one opponent"}
	ErrDuplicatePlayer      = &Error{Kind: KindInvalid, Code: "duplicate_player", Message: "a player can only be invited once"}
	ErrInviteNotFriend      = &Error{Kind: KindForbidden, Code: "invite_not_friend", Message: "you can only invite friends"}
	ErrInviteNotPending     = &Error{Kind: KindConflict, Code: "invite_not_pending", Message: "you already answered this invitation"}
	ErrCreatorCannotDecline = &Error{Kind: KindConflict, Code: "creator_cannot_decline", Message: "the creator cannot decline, cancel the game instead"}
	ErrOnlyCreatorCanCancel = &Error{Kind: KindForbidden, Code: "only_creator_can_cancel", Message: "only the creator can cancel a game"}
	ErrGameNotWaiting       = &Error{Kind: KindConflict, Code: "game_not_waiting", Message: "the game has already started"}
	ErrGameNotInProgress    = &Error{Kind: KindConflict, Code: "game_not_in_progress", Message: "the game is not running"}
	ErrNotYourTurn          = &Error{Kind: KindConflict, Code: "not_your_turn", Message: "it is not your turn"}
	ErrPlayerInactive       = &Error{Kind: KindConflict, Code: "player_inactive", Message: "you are no longer playing in this game"}
	ErrGameChanged          = &Error{Kind: KindConflict, Code: "game_changed", Message: "the game changed meanwhile, reload it"}
	ErrExchangeNotPossible  = &Error{Kind: KindUnprocessable, Code: "exchange_not_possible", Message: "not enough tiles left in the bag to exchange"}
	ErrTileNotInRack        = &Error{Kind: KindUnprocessable, Code: "tile_not_in_rack", Message: "a tile is not on your rack"}
	ErrNoTilesToExchange    = &Error{Kind: KindInvalid, Code: "no_tiles", Message: "choose at least one tile"}
)

// Single player levels.
var (
	ErrLevelNotFound = &Error{Kind: KindNotFound, Code: "level_not_found", Message: "level does not exist"}
)

// InvalidMove is returned when a placement breaks the rules. Code is one of
// the placement codes of the game package, Word is set for invalid_word.
type InvalidMove struct {
	Code string
	Word string
}

func (e *InvalidMove) Error() string {
	if e.Word != "" {
		return "invalid move: " + e.Code + " (" + e.Word + ")"
	}
	return "invalid move: " + e.Code
}
