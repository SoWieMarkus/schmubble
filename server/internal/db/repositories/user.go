package repositories

import (
	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/db/models"
)

type UserRepository interface {
	Repository[models.User]
	FindById(userID int64) (*models.User, error)
}

type PostgresUserRepository struct {
	*PostgresRepository[models.User]
}

func NewPostgresUserRepository(db *db.Database) *PostgresUserRepository {
	return &PostgresUserRepository{
		PostgresRepository: NewPostgresRepository[models.User](db),
	}
}

func (r *PostgresUserRepository) FindById(userID int64) (*models.User, error) {
	var user models.User
	tableName := models.User{}.TableName()
	err := r.DB.SelectOne(&user, "SELECT * FROM "+tableName+" WHERE id = $1", userID)
	if err != nil {
		return nil, err
	}
	return &user, nil
}
