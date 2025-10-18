package repositories

import (
	"github.com/SoWieMarkus/schmubble/server/internal/db"
)

type Repository[T db.Table] interface {
	Create(item *T) error
	Delete(item *T) (int64, error)
	Update(item *T) (int64, error)
}

type PostgresRepository[T db.Table] struct {
	DB *db.Database
}

func NewPostgresRepository[T db.Table](db *db.Database) *PostgresRepository[T] {
	var table T
	if err := db.CreateTable(db.AddTable(table)); err != nil {
		panic(err)
	}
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
