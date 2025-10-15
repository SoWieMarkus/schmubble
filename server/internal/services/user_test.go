package services

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/db/models"
	"github.com/SoWieMarkus/schmubble/server/internal/db/repositories"
	"github.com/SoWieMarkus/schmubble/server/testlib"
)

func createUserService(db db.Database) *UserService {
	userRepository := repositories.NewPostgresUserRepository(&db)
	playerRepository := repositories.NewPostgresPlayerRepository(&db)
	statisticsRepository := repositories.NewPostgresStatisticsRepository(&db)
	return NewUserService(userRepository, playerRepository, statisticsRepository)
}

func TestUserService_NewUserService(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	userRepository := repositories.NewPostgresUserRepository(&db)
	playerRepository := repositories.NewPostgresPlayerRepository(&db)
	statisticsRepository := repositories.NewPostgresStatisticsRepository(&db)
	userService := NewUserService(userRepository, playerRepository, statisticsRepository)
	if userService == nil {
		panic("Failed to create UserService")
	}

	if userService.userRepository != userRepository {
		t.Errorf("Expected userRepository to be set correctly")
	}
	if userService.playerRepository != playerRepository {
		t.Errorf("Expected playerRepository to be set correctly")
	}
	if userService.statisticsRepository != statisticsRepository {
		t.Errorf("Expected statisticsRepository to be set correctly")
	}
}

func TestUserService_CreateUser(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	if err := db.CreateTable(
		db.AddTable(models.User{}),
		db.AddTable(models.Player{}),
		db.AddTable(models.Statistics{}),
	); err != nil {
		t.Fatalf("failed to create User table: %v", err)
	}

	userService := createUserService(db)
	if userService == nil {
		t.Errorf("Failed to create UserService")
		return
	}

	username := "testuser"
	email := "test@example.com"
	password := "securepassword"

	err := userService.CreateUser(username, email, password)
	if err != nil {
		t.Errorf("Failed to create user: %v", err)
	}
}
