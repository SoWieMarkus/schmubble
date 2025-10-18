package repositories

import (
	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/db/models"
)

type GameParticipantRepository interface {
	Repository[models.GameParticipant]
	FindByGameID(gameID int64) ([]models.GameParticipant, error)
}

type PostgresGameParticipantRepository struct {
	*PostgresRepository[models.GameParticipant]
}

func NewPostgresGameParticipantRepository(db *db.Database) *PostgresGameParticipantRepository {
	return &PostgresGameParticipantRepository{
		PostgresRepository: NewPostgresRepository[models.GameParticipant](db),
	}
}

func (r *PostgresGameParticipantRepository) FindByGameID(gameID int64) ([]models.GameParticipant, error) {
	var participants []models.GameParticipant
	tableName := models.GameParticipant{}.TableName()
	_, err := r.DB.Select(&participants, "SELECT * FROM "+tableName+" WHERE game_id = $1", gameID)
	return participants, err
}
