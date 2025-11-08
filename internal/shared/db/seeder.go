package db

import "context"

// Seeder defines the interface for database seeders.
type Seeder interface {
	Seed(ctx context.Context, db *Database) error
}

type SeederManager struct {
	seeders []Seeder
}

func NewSeederManager(seeders ...Seeder) *SeederManager {
	return &SeederManager{seeders: seeders}
}

func (sm *SeederManager) Run(ctx context.Context, db *Database) error {
	for _, seeder := range sm.seeders {
		if err := seeder.Seed(ctx, db); err != nil {
			return err
		}
	}
	return nil
}
