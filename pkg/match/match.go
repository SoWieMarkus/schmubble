// Package match runs the rules of a whole game: starting it, applying moves,
// passing the turn on and finishing it. Storage is up to the caller, which
// provides the game, its players and moves through interfaces.
package match

import (
	"errors"
	"fmt"
	"slices"

	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/engine"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

const MinRequiredPlayers = 2
const RackSize = 7

var ErrInvalidState = errors.New("invalid state")
var ErrNotAllPlayersReady = errors.New("not all players are ready")
var ErrNotPlayersTurn = errors.New("not player's turn")
var ErrFinishRemainingTilesInBag = errors.New("cannot finish game while tiles remain in bag")
var ErrFinishNoPlayerEmptiedRack = errors.New("no player has emptied their rack")
var ErrFinishNotEnoughConsecutiveMoves = errors.New("not enough moves to determine consecutive passes")
var ErrFinishLastMovesNotAllPassesOrForfeits = errors.New("last moves are not all passes or forfeits")
var ErrGameCanNotBeFinished = errors.New("game cannot be finished yet")
var ErrInvalidPayload = errors.New("invalid payload")
var ErrNoTilesToExchangeProvided = errors.New("no tiles to exchange")
var ErrTileNotInRack = errors.New("tile not found in rack")
var ErrNoTilesToExchangeAvailable = errors.New("no tiles to exchange available in bag")
var ErrNoTilesToPlace = errors.New("no tiles to place")
var ErrTooManyTilesToPlace = errors.New("too many tiles to place")
var ErrInvalidJokerTile = errors.New("joker must be assigned a letter of the alphabet and score zero")

type Match struct {
	Game     Game
	Players  []Player
	Moves    []Move
	language *language.Language
}

func New(game Game, players []Player, moves []Move, language *language.Language) *Match {
	return &Match{
		Game:     game,
		Players:  players,
		Moves:    moves,
		language: language,
	}
}

// Try to start the game. Will return an error if the game cannot be started.
// Will not return an error if the game is abandoned due to insufficient players.
// Check the game state after calling to determine the result.
// first picks the player who moves first: active player first modulo the
// number of active players, in seat order. Pass a random value for a fair start.
func (s *Match) Start(first uint64) error {
	state := s.Game.GetState()
	if state != GameStateWaitingForPlayers {
		return ErrInvalidState
	}

	// Count how many players are ready.
	// If not all players are ready, return an error.
	readyCount := 0
	for _, player := range s.Players {
		if player.Pending() {
			return ErrNotAllPlayersReady
		}
		if player.Ready() {
			readyCount++
		}
	}

	// All players are ready.
	// Abandon the game if there are not enough players.
	if readyCount < MinRequiredPlayers {
		s.Game.SetState(GameStateAbandoned)
		return nil
	}

	bag := s.Game.GetBag()
	active := make([]Player, 0, len(s.Players))
	for idx, player := range s.Players {
		if !player.IsActive() {
			continue
		}

		player.SetTurnOrder(idx)
		initialTiles := bag.Draw(RackSize)
		rack := tiles.Rack(initialTiles)
		player.SetRack(rack)
		active = append(active, player)
	}

	// Play continues in seat order from the first player.
	s.Game.SetCurrentPlayerIndex(active[first%uint64(len(active))].GetTurnOrder())

	s.Game.SetBag(bag)
	s.Game.SetState(GameStateInProgress)
	return nil
}

// Get the current player whose turn it is
func (s *Match) GetCurrentPlayer() Player {
	currentIndex := s.Game.GetCurrentPlayerIndex()
	for _, player := range s.Players {
		if player.GetTurnOrder() == currentIndex {
			return player
		}
	}
	panic("current player not found")
}

func (s *Match) ApplyMove(playerID int64, isBot bool, move Move) error {
	if s.Game.GetState() != GameStateInProgress {
		return ErrInvalidState
	}
	currentPlayer := s.GetCurrentPlayer()
	if currentPlayer.GetID() != playerID || currentPlayer.IsBot() != isBot {
		return ErrNotPlayersTurn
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
		currentPlayer.Forfeit()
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
	return nil
}

func (s *Match) applyExchangeMove(player Player, move Move) error {
	rack := player.GetRack()

	payload := move.GetPayload()
	tilesFromPayload, err := tiles.DecodeTiles(payload)
	if err != nil {
		return ErrInvalidPayload
	}
	if len(tilesFromPayload) == 0 {
		return ErrNoTilesToExchangeProvided
	}

	tilesToExchange := []tiles.Tile{}
	for _, tile := range tilesFromPayload {
		tileFromRack, err := rack.Pop(tile)
		if err != nil {
			return ErrTileNotInRack
		}
		tilesToExchange = append(tilesToExchange, *tileFromRack)
	}

	bag := s.Game.GetBag()
	exchangedTiles, err := bag.Exchange(tilesToExchange)
	if err != nil {
		return ErrNoTilesToExchangeAvailable
	}

	rack.Add(exchangedTiles...)
	player.SetRack(rack)
	s.Game.SetBag(bag)
	return nil
}

// Load the board with the current state including all previously placed tiles.
func (s *Match) loadBoard() *board.Board {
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
func (s *Match) Validate(tiles []board.TilePlacement) (*board.Result, error) {
	if len(tiles) == 0 {
		return nil, ErrNoTilesToPlace
	}
	if len(tiles) > RackSize {
		return nil, ErrTooManyTilesToPlace
	}

	for _, placement := range tiles {
		if placement.Tile.IsJoker && !s.isValidJokerTile(placement.Tile) {
			return nil, ErrInvalidJokerTile
		}
	}

	board := s.loadBoard()

	processor := engine.NewProcessor(board, s.language)

	result, err := processor.Process(tiles)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// A joker is placed with the letter the player has chosen for it,
// but it is stored in the rack as a plain joker tile.
func rackTileFor(placed tiles.Tile) tiles.Tile {
	if placed.IsJoker {
		return tiles.Joker()
	}
	return placed
}

// A placed joker must carry a letter of the game's alphabet and must not score any points.
func (s *Match) isValidJokerTile(tile tiles.Tile) bool {
	if tile.Score != 0 || tile.Letter == tiles.JokerTileLetter {
		return false
	}
	return slices.Contains(s.language.Alphabet, tile.Letter)
}

// Apply a place move to the game state.
func (s *Match) applyPlaceMove(player Player, move Move) error {
	tiles, err := board.DecodeTilePlacements(move.GetPayload())
	if err != nil {
		return ErrInvalidPayload
	}

	// Check that the player has the tiles in their rack and remove them from the rack.
	rack := player.GetRack()
	for _, placement := range tiles {
		if _, err := rack.Pop(rackTileFor(placement.Tile)); err != nil {
			return ErrTileNotInRack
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

func (s *Match) Next() {
	currentIndex := s.Game.GetCurrentPlayerIndex()
	maxTries := len(s.Players)
	tries := 0
	for tries < maxTries {
		currentIndex = (currentIndex + 1) % len(s.Players)
		// Get player by turn order
		var nextPlayer Player
		for _, player := range s.Players {
			if player.GetTurnOrder() == currentIndex {
				nextPlayer = player
				break
			}
		}
		if nextPlayer == nil {
			panic("next player not found")
		}
		if nextPlayer.IsActive() {
			break
		}
		tries++
	}
	if tries == maxTries {
		panic("no active players found")
	}
	s.Game.SetCurrentPlayerIndex(currentIndex)
}

// Count the number of active (not forfeited) players
func (s *Match) amountOfActivePlayers() int {
	activePlayers := 0
	for _, player := range s.Players {
		if player.IsActive() {
			activePlayers++
		}
	}
	return activePlayers
}

// Check if the game can be finished by empty bag and at least one player with empty rack
func (s *Match) checkFinishByEmptyRack() error {
	bag := s.Game.GetBag()
	if len(bag) > 0 {
		return ErrFinishRemainingTilesInBag
	}

	var winner Player
	for _, player := range s.Players {
		if !player.IsActive() {
			continue
		}
		rack := player.GetRack()
		if len(rack) == 0 {
			winner = player
			break
		}
	}

	if winner == nil {
		return ErrFinishNoPlayerEmptiedRack
	}

	return nil
}

// Check if the last n*2 moves are passes or forfeits (where n is the number of active participants)
func (s *Match) checkFinishByConsecutivePasses() error {
	activePlayers := s.amountOfActivePlayers()
	requiredPasses := activePlayers * 2
	if len(s.Moves) < requiredPasses {
		return ErrFinishNotEnoughConsecutiveMoves
	}

	for i := len(s.Moves) - requiredPasses; i < len(s.Moves); i++ {
		moveType := s.Moves[i].GetType()
		if moveType != MoveTypePass && moveType != MoveTypeForfeit {
			return ErrFinishLastMovesNotAllPassesOrForfeits
		}
	}

	return nil
}

// Final scoring when the game ends regularly:
// every active player loses the value of the tiles left on their rack.
// A player who emptied their rack gains the sum of all other players' remaining tiles.
func (s *Match) settleRemainingRacks() {
	total := 0
	var emptiedRack Player
	for _, player := range s.Players {
		if !player.IsActive() {
			continue
		}
		rack := player.GetRack()
		if len(rack) == 0 && emptiedRack == nil {
			emptiedRack = player
			continue
		}
		value := 0
		for _, tile := range rack {
			value += tile.Score
		}
		player.AddScore(-value)
		total += value
	}
	if emptiedRack != nil && len(s.Game.GetBag()) == 0 {
		emptiedRack.AddScore(total)
	}
}

// Try to finish the game. Will return an error if the game cannot be finished yet.
// Will set the game state to completed if the game is finished.
// Check the game state after calling to determine the result.
func (s *Match) Finish() error {
	if s.Game.GetState() != GameStateInProgress {
		return ErrInvalidState
	}

	// Check if less than 2 (min required players) active participants remain.
	if s.amountOfActivePlayers() < MinRequiredPlayers {
		s.Game.SetState(GameStateCompleted)
		return nil
	}

	// Check if the bag is empty and a player has emptied their rack.
	if err := s.checkFinishByEmptyRack(); err == nil {
		s.settleRemainingRacks()
		s.Game.SetState(GameStateCompleted)
		return nil
	}

	// Check if all active players have passed or forfeited in the last n*2 moves.
	if err := s.checkFinishByConsecutivePasses(); err == nil {
		s.settleRemainingRacks()
		s.Game.SetState(GameStateCompleted)
		return nil
	}

	return ErrGameCanNotBeFinished
}

// Returns nil if the game is not completed yet.
// Otherwise returns the result of the game. (Winner and winning score)
func (s *Match) GetResult() *Result {
	if s.Game.GetState() != GameStateCompleted {
		return nil
	}

	highestScore := 0
	winners := []Player{}

	for _, player := range s.Players {
		if !player.IsActive() {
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

func (s *Match) GetID() int64 {
	return s.Game.GetID()
}
