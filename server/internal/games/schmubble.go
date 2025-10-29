package schmubble

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/dictionary"
	"github.com/SoWieMarkus/schmubble/core/engine"
	"github.com/SoWieMarkus/schmubble/core/game"
	"github.com/SoWieMarkus/schmubble/server/internal/models"
)

const MinRequiredParticipantsToStart = 2
const RackSize = 7

type Schmubble struct {
	Game         *models.SchmubbleGame
	Participants []*models.SchmubbleParticipant
	Moves        []*models.SchmubbleMove
	board        *board.Board
	bag          *game.Bag
}

func EncodeMovePlay(placements []board.TilePlacement) string {
	encodedPlacements := []string{}
	for _, placement := range placements {
		encodedPlacements = append(encodedPlacements, placement.Encode())
	}
	return strings.Join(encodedPlacements, "|")
}

func EncodeMoveExchange(tiles []board.Tile) string {
	encodedTiles := []string{}
	for _, tile := range tiles {
		encodedTiles = append(encodedTiles, tile.Encode())
	}
	return strings.Join(encodedTiles, "|")
}

func DecodeMovePlay(data string) ([]board.TilePlacement, error) {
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

func DecodeMoveExchange(data string) ([]board.Tile, error) {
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

func NewSchmubbleGame(game *models.SchmubbleGame, participants []*models.SchmubbleParticipant, moves []*models.SchmubbleMove) *Schmubble {
	schmubbleBoard, err := board.Default()
	if err != nil {
		panic(fmt.Sprintf("failed to create default board: %v", err))
	}
	if game == nil {
		panic("passed nil for game")
	}
	if slices.Contains(participants, nil) {
		panic("passed nil pointer for participant")
	}
	if slices.Contains(moves, nil) {
		panic("passed nil pointer for move")
	}

	// Apply all previous moves to the game
	for _, move := range moves {
		if move.Type != models.SchmubbleMoveTypePlay {
			continue
		}
		// Decode placements
		placements, err := DecodeMovePlay(move.Data)
		if err != nil {
			panic(fmt.Sprintf("failed to decode move play: %v", err))
		}
		// Apply placements to the board
		schmubbleBoard.SetTile(placements...)
	}

	bag, err := board.DecodeBag(game.Bag)
	if err != nil {
		panic(fmt.Sprintf("failed to decode bag: %v", err))
	}
	bag.Shuffle(time.Now().UnixNano())

	return &Schmubble{
		Game:         game,
		Participants: participants,
		Moves:        moves,
		board:        schmubbleBoard,
		bag:          bag,
	}
}

func (s *Schmubble) Start() error {
	// Can't start a game that is not waiting for participants
	if !s.Game.IsWaitingForParticipants() {
		return fmt.Errorf("game is not waiting for participants")
	}

	acceptedCount := 0

	for _, participant := range s.Participants {
		// Check if we are waiting for at least one more player
		if participant.InviteStatus == models.SchmubbleParticipantInvitePending {
			return fmt.Errorf("at least one pending invite")
		}
		// Count how many people have accepted the game
		if participant.InviteStatus == models.SchmubbleParticipantInviteAccepted {
			acceptedCount++
		}
	}

	if acceptedCount < MinRequiredParticipantsToStart {
		s.Game.SetAbandon()
		return nil
	}

	// Draw tiles for each participant
	for _, participant := range s.Participants {
		if !participant.IsActive() {
			continue
		}
		// Draw tiles for the participant
		tiles := s.bag.Draw(RackSize)
		rack := board.NewRack(tiles)
		participant.Rack = rack.Encode()
	}

	s.Game.SetRunning()
	return nil
}

func (s *Schmubble) Next() error {
	if !s.Game.IsRunning() {
		return fmt.Errorf("game is not running")
	}

	currentTurnIndex := s.Game.CurrentTurnIndex
	for {
		currentTurnIndex++
		if currentTurnIndex > len(s.Participants) {
			currentTurnIndex = 1
		}
		participant := s.GetParticipantByTurnOrder(currentTurnIndex)
		if participant == nil {
			panic("participant not found for turn order index " + fmt.Sprint(currentTurnIndex))
		}
		if !participant.IsActive() {
			continue
		}
		s.Game.CurrentTurnIndex = currentTurnIndex
		break
	}
	return nil
}

func (s *Schmubble) GetParticipantByTurnOrder(turnOrder int) *models.SchmubbleParticipant {
	for _, participant := range s.Participants {
		if participant.TurnOrder == turnOrder {
			return participant
		}
	}
	return nil
}

func (s *Schmubble) GetCurrentParticipant() *models.SchmubbleParticipant {
	return s.GetParticipantByTurnOrder(s.Game.CurrentTurnIndex)
}

func (s *Schmubble) AnswerGameInvitation(participantID int64, isBot bool, accept bool) error {
	if !s.Game.IsWaitingForParticipants() {
		return fmt.Errorf("game is not waiting for participants")
	}

	participant := s.GetParticipantByID(participantID, isBot)
	if participant == nil {
		return fmt.Errorf("participant not found")
	}
	if participant.InviteStatus != models.SchmubbleParticipantInvitePending {
		return fmt.Errorf("participant has already answered the invitation")
	}
	answer := models.SchmubbleParticipantInviteDeclined
	if accept {
		answer = models.SchmubbleParticipantInviteAccepted
	}
	participant.InviteStatus = answer
	return nil
}

func (s *Schmubble) Finish() error {
	if s.Game == nil {
		return fmt.Errorf("passed nil for game")
	}
	if !s.Game.IsRunning() {
		return fmt.Errorf("game is not running")
	}

	activeParticipants := 0
	for _, participant := range s.Participants {
		if participant.IsActive() {
			activeParticipants++
		}
	}
	if activeParticipants < MinRequiredParticipantsToStart {
		// TODO: Game is over due to insufficient active participants
		return nil
	}

	var winner *models.SchmubbleParticipant
	for _, participant := range s.Participants {
		if !participant.IsActive() {
			continue
		}
		rack, err := board.DecodeRack(participant.Rack)
		if err != nil {
			panic(fmt.Sprintf("failed to decode rack for participant %d (%s): %v", participant.ParticipantID, participant.Rack, err))
		}
		if rack.Count() == 0 {
			winner = participant
			break
		}
	}
	if winner != nil && s.bag.Count() == 0 {
		// TODO: Game is over due to empty rack and bag

		// TODO distribute remaining tiles and adjust scores

		s.Game.SetOver()
		return nil
	}

	s.Game.SetOver()
	// TODO: Check if the last n*2 moves are passes or forfeits (where n is the number of active participants)
	return nil
}

func (s *Schmubble) IsParticipantTurn(participantID int64, isBot bool) bool {
	participant := s.GetParticipantByID(participantID, isBot)
	if participant == nil {
		return false
	}
	if !participant.IsActive() {
		return false
	}
	if !s.Game.IsRunning() {
		return false
	}
	return s.Game.CurrentTurnIndex == participant.TurnOrder
}

func (s *Schmubble) Forfeit(participantID int64, isBot bool) error {
	if !s.IsParticipantTurn(participantID, isBot) {
		return fmt.Errorf("not participant's turn to forfeit")
	}
	participant := s.GetParticipantByID(participantID, isBot)
	participant.Forfeited = true
	// Tiles of the forfeiting participant are not returned to the bag.
	// The reason for this:
	// Imagine a situation where the bag is already empty.
	// If we would return the tiles to the bag at this point the next player
	// would have to draw the tiles that the forfeiting player just returned.
	// This would be unfair as the next player would get more tiles than
	// the other players.
	s.Moves = append(s.Moves, &models.SchmubbleMove{
		GameID:         s.Game.ID,
		Type:           models.SchmubbleMoveTypeForfeit,
		TurnOrderIndex: participant.TurnOrder,
	})
	return nil
}

func (s *Schmubble) Pass(participantID int64, isBot bool) error {
	if !s.IsParticipantTurn(participantID, isBot) {
		return fmt.Errorf("not participant's turn to pass")
	}
	participant := s.GetParticipantByID(participantID, isBot)

	s.Moves = append(s.Moves, &models.SchmubbleMove{
		GameID:         s.Game.ID,
		Type:           models.SchmubbleMoveTypePass,
		TurnOrderIndex: participant.TurnOrder,
	})

	return nil
}

func (s *Schmubble) Play(participantID int64, isBot bool, placements []board.TilePlacement) (*engine.Result, error) {
	if !s.IsParticipantTurn(participantID, isBot) {
		return nil, fmt.Errorf("not participant's turn to play")
	}
	participant := s.GetParticipantByID(participantID, isBot)
	if participant == nil {
		return nil, fmt.Errorf("participant not found")
	}

	// Check that the played tiles are in the participant's rack
	rack, err := board.DecodeRack(participant.Rack)
	if err != nil {
		panic(fmt.Sprintf("failed to decode rack for participant %d: %v", participant.ParticipantID, err))
	}
	for _, placement := range placements {
		_, err := rack.Pop(placement.Tile)
		if err != nil {
			return nil, fmt.Errorf("tile to play not found in rack: %v", placement.Encode())
		}
	}

	language := dictionary.Languages[s.Game.Language]
	result := engine.Process(s.board, language, placements)
	if !result.Valid {
		return &result, nil
	}

	// Update participant's rack
	for _, tile := range s.bag.Draw(len(placements)) {
		rack.Add(tile)
	}

	participant.Rack = rack.Encode()
	participant.Score += result.Score()

	s.Game.Bag = s.bag.Encode()

	s.Moves = append(s.Moves, &models.SchmubbleMove{
		GameID:         s.Game.ID,
		Type:           models.SchmubbleMoveTypePlay,
		TurnOrderIndex: participant.TurnOrder,
		Data:           EncodeMovePlay(placements),
	})
	return &result, nil
}

func (s *Schmubble) ExchangeTiles(participantID int64, isBot bool, tiles []board.Tile) error {
	if !s.IsParticipantTurn(participantID, isBot) {
		return fmt.Errorf("not participant's turn to exchange")
	}
	participant := s.GetParticipantByID(participantID, isBot)
	if participant == nil {
		return fmt.Errorf("participant not found")
	}

	rack, err := board.DecodeRack(participant.Rack)
	if err != nil {
		return fmt.Errorf("failed to decode rack for participant %d: %v", participant.ParticipantID, err)
	}

	tilesToExchange := []board.Tile{}

	// Validate that the participant has the tiles to exchange
	for _, tile := range tiles {
		tileFromRack, err := rack.Pop(tile)
		if err != nil {
			return fmt.Errorf("tile to exchange not found in rack: %v", err)
		}
		tilesToExchange = append(tilesToExchange, *tileFromRack)
	}

	exchangedTiles, err := s.bag.Exchange(tilesToExchange)
	if err != nil {
		return fmt.Errorf("failed to exchange tiles: %v", err)
	}
	rack.Add(exchangedTiles...)
	participant.Rack = rack.Encode()
	s.Game.Bag = s.bag.Encode()

	s.Moves = append(s.Moves, &models.SchmubbleMove{
		GameID:         s.Game.ID,
		Type:           models.SchmubbleMoveTypeExchange,
		TurnOrderIndex: participant.TurnOrder,
		Data:           EncodeMoveExchange(tilesToExchange),
	})
	return nil
}

func (s *Schmubble) ValidateTurn(placements []board.TilePlacement) *engine.Result {
	language := dictionary.Languages[s.Game.Language]
	result := engine.Process(s.board, language, placements)
	return &result
}

func (s *Schmubble) GetParticipantByID(participantID int64, isBot bool) *models.SchmubbleParticipant {
	for _, participant := range s.Participants {
		if participant.ParticipantID == participantID && participant.IsBot == isBot {
			return participant
		}
	}
	return nil
}
