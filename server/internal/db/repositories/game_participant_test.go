package repositories

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/db/models"
	"github.com/SoWieMarkus/schmubble/server/testlib"
)

func TestPostgresGameParticipantRepository_FindByGameID(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()
	participantRepo := NewPostgresGameParticipantRepository(&db)
	if err := db.CreateTable(db.AddTable(models.GameParticipant{})); err != nil {
		t.Fatalf("failed to create existing table: %v", err)
	}

	// Insert test participants
	participants := []any{
		&models.GameParticipant{GameID: 1, ParticipantID: 1, IsBot: false},
		&models.GameParticipant{GameID: 1, ParticipantID: 2, IsBot: true},
		&models.GameParticipant{GameID: 2, ParticipantID: 3, IsBot: false},
	}
	if err := db.Insert(participants...); err != nil {
		t.Fatalf("failed to insert test participants: %v", err)
	}

	// Retrieve participants by game ID 1
	retrievedParticipants, err := participantRepo.FindByGameID(1)
	if err != nil {
		t.Fatalf("failed to retrieve participants: %v", err)
	}
	if len(retrievedParticipants) != 2 {
		t.Errorf("expected 2 participants, but got %d", len(retrievedParticipants))
	}

	for _, participant := range retrievedParticipants {
		if participant.GameID != 1 {
			t.Errorf("expected GameID to be 1, but got %d", participant.GameID)
		}
	}

	// Retrieve participants by game ID 2
	retrievedParticipants, err = participantRepo.FindByGameID(2)
	if err != nil {
		t.Fatalf("failed to retrieve participants: %v", err)
	}
	if len(retrievedParticipants) != 1 {
		t.Errorf("expected 1 participant, but got %d", len(retrievedParticipants))
	}
	if retrievedParticipants[0].GameID != 2 {
		t.Errorf("expected GameID to be 2, but got %d", retrievedParticipants[0].GameID)
	}

	// Retrieve participants by non-existing game ID
	retrievedParticipants, err = participantRepo.FindByGameID(999)
	if err != nil {
		t.Fatalf("failed to retrieve participants: %v", err)
	}
	if len(retrievedParticipants) != 0 {
		t.Errorf("expected 0 participants, but got %d", len(retrievedParticipants))
	}
}
