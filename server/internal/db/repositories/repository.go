package repositories

import "github.com/SoWieMarkus/schmubble/server/internal/db"

type Repository[T any] interface {
	Create(item *T) error
	Delete(item *T) (int64, error)
	Update(item *T) (int64, error)
}

type PostgresRepository[T any] struct {
	DB *db.Database
}

func NewPostgresRepository[T any](db *db.Database) *PostgresRepository[T] {
	return &PostgresRepository[T]{DB: db}
}

func (r *PostgresRepository[T]) Create(item *T) error {
	return r.DB.Insert(item)
}

func (r *PostgresRepository[T]) Delete(item *T) (int64, error) {
	return r.DB.Delete(item)
}

func (r *PostgresRepository[T]) Update(item *T) (int64, error) {
	return r.DB.Update(item)
}
