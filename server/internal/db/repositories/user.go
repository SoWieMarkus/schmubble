package repositories

import (
	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/db/models"
)

type UserRepository interface {
	Repository[models.User]
}

type PostgresUserRepository struct {
	*PostgresRepository[models.User]
}

func NewPostgresUserRepository(db *db.Database) *PostgresUserRepository {
	return &PostgresUserRepository{
		PostgresRepository: NewPostgresRepository[models.User](db),
	}
}
