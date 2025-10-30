package game

import (
	"errors"
	"fmt"
	"strings"

	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/dictionary"
	"github.com/SoWieMarkus/schmubble/core/engine"
)

const MinRequiredPlayers = 2
const RackSize = 7
const BingoBonus = 50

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
	GetTurnNumber() int
	SetTurnNumber(turnNumber int)
}

func EncodeTilePlacements(placements []board.TilePlacement) string {
	encodedPlacements := []string{}
	for _, placement := range placements {
		encodedPlacements = append(encodedPlacements, placement.Encode())
	}
	return strings.Join(encodedPlacements, "|")
}

func EncodeTiles(tiles []board.Tile) string {
	encodedTiles := []string{}
	for _, tile := range tiles {
		encodedTiles = append(encodedTiles, tile.Encode())
	}
	return strings.Join(encodedTiles, "|")
}

func DecodeTilePlacements(data string) ([]board.TilePlacement, error) {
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

func DecodeTiles(data string) ([]board.Tile, error) {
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
	IsBot() bool
	GetRack() Rack
	SetRack(rack Rack)
	Ready() bool
	HasForfeited() bool
	SetForfeited()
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

type MovePlaceResult struct {
	MainWord      board.Word   `json:"main_word"`
	AdjacentWords []board.Word `json:"adjacent_words"`
	Score         int          `json:"score"`
}

type GameState string

const (
	GameStateWaitingForPlayers GameState = "waiting_for_players"
	GameStateInProgress        GameState = "in_progress"
	GameStateAbandoned         GameState = "abandoned"
	GameStateCompleted         GameState = "completed"
)

type Game interface {
	GetID() int64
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
	Game     Game
	Players  []Player
	Moves    []Move
	language dictionary.Language
}

func NewSchmubbleGame(game Game, players []Player, moves []Move, language dictionary.Language) *Schmubble {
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
		tiles := bag.Draw(RackSize)
		rack := NewRack(tiles)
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
	s.Moves = append(s.Moves, move)
	move.SetTurnNumber(len(s.Moves))
	s.Next()
	return nil
}

func (s *Schmubble) applyExchangeMove(player Player, move Move) error {
	rack := player.GetRack()

	payload := move.GetPayload()
	tiles, err := DecodeTiles(payload)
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

	bag := s.Game.GetBag()
	exchangedTiles, err := bag.Exchange(tilesToExchange)
	if err != nil {
		return fmt.Errorf("failed to exchange tiles: %v", err)
	}

	rack.Add(exchangedTiles...)
	player.SetRack(rack)
	s.Game.SetBag(bag)
	return nil
}

// Load the board with the current state including all previously placed tiles.
func (s *Schmubble) loadBoard() *board.Board {
	board := s.Game.GetBoard()
	for _, move := range s.Moves {
		if move.GetType() != MoveTypePlace {
			continue
		}
		placedTiles, err := DecodeTilePlacements(move.GetPayload())
		if err != nil {
			panic(fmt.Sprintf("failed to decode previously placed tiles: %v", err))
		}
		if err := board.SetTile(placedTiles...); err != nil {
			panic(fmt.Sprintf("failed to place previously placed tiles: %v", err))
		}
	}
	return board
}

// Check if a list of tiles can be legally placed on the board.
// Returns the formed main word, adjacent words and the total score if valid.
func (s *Schmubble) Validate(tiles []board.TilePlacement) (*MovePlaceResult, error) {
	if len(tiles) == 0 {
		return nil, fmt.Errorf("no tiles to place")
	}
	if len(tiles) > RackSize {
		return nil, fmt.Errorf("too many tiles to place")
	}

	board := s.loadBoard()

	validator := engine.NewValidator(board)

	// Check that all placements have valid coordinates and the cells are empty
	if err := validator.ValidateCellsExistAndAreEmpty(tiles); err != nil {
		return nil, err
	}

	// Validate that we are not placing two or more tiles on the same coordinate
	if err := validator.ValidateNoDuplicates(tiles); err != nil {
		return nil, err
	}

	// Get the axis of the placements (horizontal or vertical).
	// This also checks that all placements are in a line.
	axis, err := validator.ValidateAxis(tiles)
	if err != nil {
		return nil, fmt.Errorf("invalid axis: %w", err)
	}

	// Check that the placements either cover the start cell or are adjacent to existing tiles.
	coversStartErr := validator.ValidateCoversStart(tiles)
	adjacentTilesErr := validator.ValidateAdjacentTiles(tiles)
	if coversStartErr != nil && adjacentTilesErr != nil {
		return nil, fmt.Errorf("tiles must cover the start cell or be adjacent to existing tiles")
	}

	// Extract all words formed by the placements and validate that they exist in the dictionary.
	extractor := engine.NewExtractor(board)
	mainWord, err := extractor.ExtractMainWord(tiles, *axis)
	if err != nil {
		return nil, fmt.Errorf("failed to extract main word: %v", err)
	}

	if !s.language.HasWord(mainWord.String()) {
		return nil, fmt.Errorf("invalid main word formed: %s", mainWord.String())
	}

	// Adjacent words are words formed orthogonally to the main word.
	orthogonal := axis.Orthogonal()
	adjacentWords := extractor.ExtractAllAdjacentWords(tiles, orthogonal)
	for _, w := range adjacentWords {
		if !s.language.HasWord(w.String()) {
			return nil, fmt.Errorf("invalid adjacent word formed: %s", w.String())
		}
	}

	// Calculate the total score of the move.
	score := 0
	score += mainWord.Score()
	for _, w := range adjacentWords {
		score += w.Score()
	}

	if len(tiles) == RackSize {
		score += BingoBonus
	}

	return &MovePlaceResult{
		AdjacentWords: adjacentWords,
		MainWord:      mainWord,
		Score:         score,
	}, nil
}

// Apply a place move to the game state.
func (s *Schmubble) applyPlaceMove(player Player, move Move) error {
	tiles, err := DecodeTilePlacements(move.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to decode place payload: %v", err)
	}

	// Check that the player has the tiles in their rack and remove them from the rack.
	rack := player.GetRack()
	for _, placement := range tiles {
		_, err := rack.Pop(placement.Tile)
		if err != nil {
			return fmt.Errorf("tile to place not found in rack: %v", err)
		}
	}

	result, err := s.Validate(tiles)
	if err != nil {
		return fmt.Errorf("failed to validate place move: %v", err)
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

	return errors.New("game cannot be finished yet")
}

// Returns nil if the game is not completed yet.
// Otherwise returns the result of the game. (Winner and winning score)
func (s *Schmubble) GetResult() *SchmubbleResult {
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

	return &SchmubbleResult{
		Winner: winners,
		Score:  highestScore,
	}
}

func (s *Schmubble) GetID() int64 {
	return s.Game.GetID()
}
