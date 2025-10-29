package game

import (
	"errors"
	"fmt"
	"strings"

	"github.com/SoWieMarkus/schmubble/core/board"
)

const MinRequiredPlayers = 2
const RackSize = 7

type MoveType string

const (
	MoveTypePlace    MoveType = "place"
	MoveTypeExchange MoveType = "exchange"
	MoveTypePass     MoveType = "pass"
	MoveTypeForfeit  MoveType = "forfeit"
)

type Move interface {
	GetType() MoveType
	GetPayload() string
}

func encodeMovePlacePayload(placements []board.TilePlacement) string {
	encodedPlacements := []string{}
	for _, placement := range placements {
		encodedPlacements = append(encodedPlacements, placement.Encode())
	}
	return strings.Join(encodedPlacements, "|")
}

func encodeMoveExchangePayload(tiles []board.Tile) string {
	encodedTiles := []string{}
	for _, tile := range tiles {
		encodedTiles = append(encodedTiles, tile.Encode())
	}
	return strings.Join(encodedTiles, "|")
}

func decodeMovePlacePayload(data string) ([]board.TilePlacement, error) {
	placements := []board.TilePlacement{}
	if data == "" {
		return placements, nil
	}
	encodedPlacements := strings.SplitSeq(data, "|")
	for encodedPlacement := range encodedPlacements {
		placement, err := board.DecodeTilePlacement(encodedPlacement)
		if err != nil {
			return nil, fmt.Errorf("failed to decode tile placement: %v", err)
		}
		placements = append(placements, *placement)
	}
	return placements, nil
}

func decodeMoveExchangePayload(data string) ([]board.Tile, error) {
	tiles := []board.Tile{}
	if data == "" {
		return tiles, nil
	}

	encodedTiles := strings.SplitSeq(data, "|")
	for encodedTile := range encodedTiles {
		tile, err := board.DecodeTile(encodedTile)
		if err != nil {
			return nil, fmt.Errorf("failed to decode tile: %v", err)
		}
		tiles = append(tiles, *tile)
	}
	return tiles, nil
}

type Player interface {
	GetID() int64
	GetRack() Rack
	SetRack(rack Rack)
	Ready() bool
	Forfeited() bool
	Forfeit()
	SetTurnOrder(order int)
	GetTurnOrder() int
	GetScore() int
	AddScore(points int)
}

type SchmubbleResult struct {
	Winner []Player
	Score  int
}

func (r SchmubbleResult) IsDraw() bool {
	return len(r.Winner) > 1
}

type GameState string

const (
	GameStateWaitingForPlayers GameState = "waiting_for_players"
	GameStateInProgress        GameState = "in_progress"
	GameStateAbandoned         GameState = "abandoned"
	GameStateCompleted         GameState = "completed"
)

type Game interface {
	GetBag() Bag
	SetBag(bag Bag)
	GetBoard() *board.Board
	GetState() GameState
	SetState(state GameState)
	GetCurrentPlayerIndex() int
	SetCurrentPlayerIndex(index int)
}

var errInvalidState = errors.New("invalid state")
var errNotAllPlayersReady = errors.New("not all players are ready")
var errNotPlayersTurn = errors.New("not player's turn")
var errFinishRemainingTilesInBag = errors.New("cannot finish game while tiles remain in bag")
var errFinishNoPlayerEmptiedRack = errors.New("no player has emptied their rack")
var errFinishNotEnoughConsecutiveMoves = errors.New("not enough moves to determine consecutive passes")
var errFinishLastMovesNotAllPassesOrForfeits = errors.New("last moves are not all passes or forfeits")

type Schmubble struct {
	game    Game
	players []Player
	moves   []Move
}

func NewSchmubbleGame(game Game, players []Player, moves []Move) *Schmubble {
	return &Schmubble{
		game:    game,
		players: players,
		moves:   moves,
	}
}

// Try to start the game. Will return an error if the game cannot be started.
// Will not return an error if the game is abandoned due to insufficient players.
// Check the game state after calling to determine the result.
func (s *Schmubble) Start() error {
	state := s.game.GetState()
	if state != GameStateWaitingForPlayers {
		return errInvalidState
	}

	// Count how many players are ready.
	// If not all players are ready, return an error.
	readyCount := 0
	for _, player := range s.players {
		if !player.Ready() {
			return errNotAllPlayersReady
		}
		readyCount++
	}

	// All players are ready.
	// Abandon the game if there are not enough players.
	if readyCount < MinRequiredPlayers {
		s.game.SetState(GameStateAbandoned)
		return nil
	}

	bag := s.game.GetBag()
	for idx, player := range s.players {
		player.SetTurnOrder(idx)
		tiles := bag.Draw(RackSize)
		rack := NewRack(tiles)
		player.SetRack(rack)
	}

	s.game.SetBag(bag)
	s.game.SetState(GameStateInProgress)
	return nil
}

// Get the current player whose turn it is
func (s *Schmubble) GetCurrentPlayer() Player {
	currentIndex := s.game.GetCurrentPlayerIndex()
	for _, player := range s.players {
		if player.GetTurnOrder() == currentIndex {
			return player
		}
	}
	panic("current player not found")
}

func (s *Schmubble) ApplyMove(playerID int64, move Move) error {
	if s.game.GetState() != GameStateInProgress {
		return errInvalidState
	}
	currentPlayer := s.GetCurrentPlayer()
	if currentPlayer.GetID() != playerID {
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
	s.moves = append(s.moves, move)
	s.Next()
	return nil
}

func (s *Schmubble) applyExchangeMove(player Player, move Move) error {
	rack := player.GetRack()

	payload := move.GetPayload()
	tiles, err := decodeMoveExchangePayload(payload)
	if err != nil {
		return fmt.Errorf("failed to decode exchange payload: %v", err)
	}
	if len(tiles) == 0 {
		return errors.New("no tiles to exchange")
	}

	tilesToExchange := []board.Tile{}
	for _, tile := range tiles {
		tileFromRack, err := rack.Pop(tile)
		if err != nil {
			return fmt.Errorf("tile to exchange not found in rack: %v", err)
		}
		tilesToExchange = append(tilesToExchange, *tileFromRack)
	}

	bag := s.game.GetBag()
	exchangedTiles, err := bag.Exchange(tilesToExchange)
	if err != nil {
		return fmt.Errorf("failed to exchange tiles: %v", err)
	}

	rack.Add(exchangedTiles...)
	player.SetRack(rack)
	s.game.SetBag(bag)
	return nil
}

func (s *Schmubble) applyPlaceMove(player Player, move Move) error {

	// TODO: draw tiles from bag after placing
	return nil
}

func (s *Schmubble) Next() {
	// TODO: Implement turn advancement logic
}

// Count the number of active (not forfeited) players
func (s *Schmubble) amountOfActivePlayers() int {
	activePlayers := 0
	for _, player := range s.players {
		if !player.Forfeited() {
			activePlayers++
		}
	}
	return activePlayers
}

// Check if the game can be finished by empty bag and at least one player with empty rack
func (s *Schmubble) checkFinishByEmptyRack() error {
	// Check if the bag is empty and at least one player has emptied their rack
	bag := s.game.GetBag()
	if len(bag) > 0 {
		return errFinishRemainingTilesInBag
	}

	var winner Player
	for _, player := range s.players {
		if player.Forfeited() {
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
	if len(s.moves) < requiredPasses {
		return errFinishNotEnoughConsecutiveMoves
	}

	for i := len(s.moves) - requiredPasses; i < len(s.moves); i++ {
		moveType := s.moves[i].GetType()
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
	if s.game.GetState() != GameStateInProgress {
		return errInvalidState
	}

	// Check if less than 2 (min required players) active participants remain.
	if s.amountOfActivePlayers() < MinRequiredPlayers {
		s.game.SetState(GameStateCompleted)
		return nil
	}

	// Check if the bag is empty and all players have emptied their racks.
	if err := s.checkFinishByEmptyRack(); err == nil {
		s.game.SetState(GameStateCompleted)
		return nil
	}

	// Check if all active players have passed or forfeited in the last n*2 moves.
	if err := s.checkFinishByConsecutivePasses(); err == nil {
		s.game.SetState(GameStateCompleted)
		return nil
	}

	return errors.New("game cannot be finished yet")
}

// Returns nil if the game is not completed yet.
// Otherwise returns the result of the game. (Winner and winning score)
func (s *Schmubble) GetResult() *SchmubbleResult {
	if s.game.GetState() != GameStateCompleted {
		return nil
	}

	highestScore := 0
	winners := []Player{}

	for _, player := range s.players {
		if player.Forfeited() {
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

	return &SchmubbleResult{
		Winner: winners,
		Score:  highestScore,
	}
}
