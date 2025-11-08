package db

import (
	"context"
	"testing"
)

type mockSeeder struct {
	count int
}

func (s *mockSeeder) Seed(ctx context.Context, db *Database) error {
	s.count++
	return nil
}

func TestSeederManager_Run(t *testing.T) {
	seeder1 := &mockSeeder{}
	seeder2 := &mockSeeder{}
	manager := NewSeederManager(seeder1, seeder2)

	if err := manager.Run(context.Background(), &Database{}); err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if seeder1.count != 1 {
		t.Errorf("Expected seeder1 to be run once, got %d", seeder1.count)
	}
	if seeder2.count != 1 {
		t.Errorf("Expected seeder2 to be run once, got %d", seeder2.count)
	}
}
