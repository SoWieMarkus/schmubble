package schmubble

import (
	"errors"
	"fmt"

	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/dictionary"
	"github.com/SoWieMarkus/schmubble/core/engine"
	"github.com/SoWieMarkus/schmubble/core/tiles"
)

const MinRequiredPlayers = 2
const RackSize = 7

var errInvalidState = errors.New("invalid state")
var errNotAllPlayersReady = errors.New("not all players are ready")
var errNotPlayersTurn = errors.New("not player's turn")
var errFinishRemainingTilesInBag = errors.New("cannot finish game while tiles remain in bag")
var errFinishNoPlayerEmptiedRack = errors.New("no player has emptied their rack")
var errFinishNotEnoughConsecutiveMoves = errors.New("not enough moves to determine consecutive passes")
var errFinishLastMovesNotAllPassesOrForfeits = errors.New("last moves are not all passes or forfeits")
var errGameCanNotBeFinished = errors.New("game cannot be finished yet")
var errInvalidPayload = errors.New("invalid payload")
var errNoTilesToExchangeProvided = errors.New("no tiles to exchange")
var errTileNotInRack = errors.New("tile not found in rack")
var errNoTilesToExchangeAvailable = errors.New("no tiles to exchange available in bag")
var errNoTilesToPlace = errors.New("no tiles to place")
var errTooManyTilesToPlace = errors.New("too many tiles to place")

type Schmubble struct {
	Game     Game
	Players  []Player
	Moves    []Move
	language *dictionary.Language
}

func NewSchmubbleGame(game Game, players []Player, moves []Move, language *dictionary.Language) *Schmubble {
	return &Schmubble{
		Game:     game,
		Players:  players,
		Moves:    moves,
		language: language,
	}
}

// Try to start the game. Will return an error if the game cannot be started.
// Will not return an error if the game is abandoned due to insufficient players.
// Check the game state after calling to determine the result.
func (s *Schmubble) Start() error {
	state := s.Game.GetState()
	if state != GameStateWaitingForPlayers {
		return errInvalidState
	}

	// Count how many players are ready.
	// If not all players are ready, return an error.
	readyCount := 0
	for _, player := range s.Players {
		if !player.Ready() {
			return errNotAllPlayersReady
		}
		readyCount++
	}

	// All players are ready.
	// Abandon the game if there are not enough players.
	if readyCount < MinRequiredPlayers {
		s.Game.SetState(GameStateAbandoned)
		return nil
	}

	bag := s.Game.GetBag()
	for idx, player := range s.Players {
		player.SetTurnOrder(idx)
		initialTiles := bag.Draw(RackSize)
		rack := tiles.Rack(initialTiles)
		player.SetRack(rack)
	}

	s.Game.SetBag(bag)
	s.Game.SetState(GameStateInProgress)
	return nil
}

// Get the current player whose turn it is
func (s *Schmubble) GetCurrentPlayer() Player {
	currentIndex := s.Game.GetCurrentPlayerIndex()
	for _, player := range s.Players {
		if player.GetTurnOrder() == currentIndex {
			return player
		}
	}
	panic("current player not found")
}

func (s *Schmubble) ApplyMove(playerID int64, isBot bool, move Move) error {
	if s.Game.GetState() != GameStateInProgress {
		return errInvalidState
	}
	currentPlayer := s.GetCurrentPlayer()
	if currentPlayer.GetID() != playerID || currentPlayer.IsBot() != isBot {
		return errNotPlayersTurn
	}
	switch move.GetType() {
	case MoveTypePass:
		// Nothing to do for pass
	case MoveTypeForfeit:
		// Tiles of the forfeiting participant are not returned to the bag.
		// The reason for this:
		// Imagine a situation where the bag is already empty.
		// If we would return the tiles to the bag at this point the next player
		// would have to draw the tiles that the forfeiting player just returned.
		// This would be unfair as the next player would get more tiles than
		// the other players.
		currentPlayer.SetForfeited()
	case MoveTypePlace:
		if err := s.applyPlaceMove(currentPlayer, move); err != nil {
			return err
		}
	case MoveTypeExchange:
		if err := s.applyExchangeMove(currentPlayer, move); err != nil {
			return err
		}

	}

	move.SetTurnNumber(len(s.Moves))
	s.Moves = append(s.Moves, move)
	s.Next()
	return nil
}

func (s *Schmubble) applyExchangeMove(player Player, move Move) error {
	rack := player.GetRack()

	payload := move.GetPayload()
	tilesFromPayload, err := tiles.DecodeTiles(payload)
	if err != nil {
		return errInvalidPayload
	}
	if len(tilesFromPayload) == 0 {
		return errNoTilesToExchangeProvided
	}

	tilesToExchange := []tiles.Tile{}
	for _, tile := range tilesFromPayload {
		tileFromRack, err := rack.Pop(tile)
		if err != nil {
			return errTileNotInRack
		}
		tilesToExchange = append(tilesToExchange, *tileFromRack)
	}

	bag := s.Game.GetBag()
	exchangedTiles, err := bag.Exchange(tilesToExchange)
	if err != nil {
		return errNoTilesToExchangeAvailable
	}

	rack.Add(exchangedTiles...)
	player.SetRack(rack)
	s.Game.SetBag(bag)
	return nil
}

// Load the board with the current state including all previously placed tiles.
func (s *Schmubble) loadBoard() *board.Board {
	b := s.Game.GetBoard()
	for _, move := range s.Moves {
		if move.GetType() != MoveTypePlace {
			continue
		}
		placedTiles, err := board.DecodeTilePlacements(move.GetPayload())
		if err != nil {
			panic(fmt.Sprintf("failed to decode previously placed tiles: %v", err))
		}
		if err := b.SetTile(placedTiles...); err != nil {
			panic(fmt.Sprintf("failed to place previously placed tiles: %v", err))
		}
	}
	return b
}

// Check if a list of tiles can be legally placed on the board.
// Returns the formed main word, adjacent words and the total score if valid.
func (s *Schmubble) Validate(tiles []board.TilePlacement) (*board.Result, error) {
	if len(tiles) == 0 {
		return nil, errNoTilesToPlace
	}
	if len(tiles) > RackSize {
		return nil, errTooManyTilesToPlace
	}

	board := s.loadBoard()

	processor := engine.NewProcessor(board, s.language)

	result, err := processor.Process(tiles)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// Apply a place move to the game state.
func (s *Schmubble) applyPlaceMove(player Player, move Move) error {
	tiles, err := board.DecodeTilePlacements(move.GetPayload())
	if err != nil {
		return errInvalidPayload
	}

	// Check that the player has the tiles in their rack and remove them from the rack.
	rack := player.GetRack()
	for _, placement := range tiles {
		_, err := rack.Pop(placement.Tile)
		if err != nil {
			return errTileNotInRack
		}
	}

	result, err := s.Validate(tiles)
	if err != nil {
		return err
	}
	player.AddScore(result.Score)

	bag := s.Game.GetBag()
	newTiles := bag.Draw(len(tiles))
	rack.Add(newTiles...)
	player.SetRack(rack)
	s.Game.SetBag(bag)
	return nil
}

func (s *Schmubble) Next() {
	// TODO: Implement turn advancement logic
}

// Count the number of active (not forfeited) players
func (s *Schmubble) amountOfActivePlayers() int {
	activePlayers := 0
	for _, player := range s.Players {
		if !player.HasForfeited() {
			activePlayers++
		}
	}
	return activePlayers
}

// Check if the game can be finished by empty bag and at least one player with empty rack
func (s *Schmubble) checkFinishByEmptyRack() error {
	bag := s.Game.GetBag()
	if len(bag) > 0 {
		return errFinishRemainingTilesInBag
	}

	var winner Player
	for _, player := range s.Players {
		if player.HasForfeited() {
			continue
		}
		rack := player.GetRack()
		if len(rack) == 0 {
			winner = player
			break
		}
	}

	if winner == nil {
		return errFinishNoPlayerEmptiedRack
	}

	return nil
}

// Check if the last n*2 moves are passes or forfeits (where n is the number of active participants)
func (s *Schmubble) checkFinishByConsecutivePasses() error {
	activePlayers := s.amountOfActivePlayers()
	requiredPasses := activePlayers * 2
	if len(s.Moves) < requiredPasses {
		return errFinishNotEnoughConsecutiveMoves
	}

	for i := len(s.Moves) - requiredPasses; i < len(s.Moves); i++ {
		moveType := s.Moves[i].GetType()
		if moveType != MoveTypePass && moveType != MoveTypeForfeit {
			return errFinishLastMovesNotAllPassesOrForfeits
		}
	}

	return nil
}

// Try to finish the game. Will return an error if the game cannot be finished yet.
// Will set the game state to completed if the game is finished.
// Check the game state after calling to determine the result.
func (s *Schmubble) Finish() error {
	if s.Game.GetState() != GameStateInProgress {
		return errInvalidState
	}

	// Check if less than 2 (min required players) active participants remain.
	if s.amountOfActivePlayers() < MinRequiredPlayers {
		s.Game.SetState(GameStateCompleted)
		return nil
	}

	// Check if the bag is empty and all players have emptied their racks.
	if err := s.checkFinishByEmptyRack(); err == nil {
		s.Game.SetState(GameStateCompleted)
		return nil
	}

	// Check if all active players have passed or forfeited in the last n*2 moves.
	if err := s.checkFinishByConsecutivePasses(); err == nil {
		s.Game.SetState(GameStateCompleted)
		return nil
	}

	return errGameCanNotBeFinished
}

// Returns nil if the game is not completed yet.
// Otherwise returns the result of the game. (Winner and winning score)
func (s *Schmubble) GetResult() *Result {
	if s.Game.GetState() != GameStateCompleted {
		return nil
	}

	highestScore := 0
	winners := []Player{}

	for _, player := range s.Players {
		if player.HasForfeited() {
			continue
		}
		if player.GetScore() > highestScore {
			highestScore = player.GetScore()
			winners = []Player{}
		}
		if player.GetScore() == highestScore {
			winners = append(winners, player)
		}
	}

	return &Result{
		Winner: winners,
		Score:  highestScore,
	}
}

func (s *Schmubble) GetID() int64 {
	return s.Game.GetID()
}
