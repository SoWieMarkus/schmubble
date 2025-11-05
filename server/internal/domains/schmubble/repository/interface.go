package repository

import (
	"github.com/SoWieMarkus/schmubble/core/schmubble"
	"github.com/SoWieMarkus/schmubble/server/internal/domains/schmubble/models"
)

type Repository interface {
	Create(game models.Game, participants []models.Player) error
	Save(schmubble *schmubble.Schmubble) error
	GetActiveGamesCountByCreatorId(creatorId int64) (int64, error)
	GetPlayersByGameID(gameID int64) ([]models.Player, error)
	GetGameById(gameID int64) (*models.Game, error)
	GetMovesByGameID(gameID int64) ([]models.Move, error)
	GetStatisticsByUserID(userID int64) (*models.Statistics, error)
	GetInvitationsByUserID(userID int64) ([]models.Game, error)
}
