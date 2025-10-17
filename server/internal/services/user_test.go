package services

import (
	"reflect"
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

	user := models.User{}
	userTableName := models.User{}.TableName()
	if err := dbEnv.DbMap.SelectOne(&user, "SELECT * FROM "+userTableName+" WHERE username=$1", username); err != nil {
		t.Errorf("Failed to retrieve user: %v", err)
		return
	}
	if user.Username != username {
		t.Errorf("Expected username %s, got %s", username, user.Username)
	}
	if user.Email != email {
		t.Errorf("Expected email %s, got %s", email, user.Email)
	}

	// Check that password was hashed
	if user.Password == password {
		t.Errorf("Expected password to be hashed, but it matches the plain text")
	}
	if user.CreatedAt.IsZero() {
		t.Errorf("Expected CreatedAt to be set, but it is zero")
	}

	if user.UserRole != models.UserRoleUser {
		t.Errorf("Expected UserRole to be 'user', got %s", user.UserRole)
	}

	player := models.Player{}
	playerTableName := models.Player{}.TableName()
	if err := dbEnv.DbMap.SelectOne(&player, "SELECT * FROM "+playerTableName+" WHERE user_id=$1", user.ID); err != nil {
		t.Errorf("Failed to retrieve player: %v", err)
		return
	}

	expectedPlayer := models.Player{
		UserID:      1,
		DisplayName: username,
		Elo:         500,
		Online:      false,
	}

	if !reflect.DeepEqual(expectedPlayer, player) {
		t.Errorf("Expected player %+v, but got %+v", expectedPlayer, player)
	}

	expectedStatistics := models.Statistics{
		UserID: 1,
	}

	statistics := models.Statistics{}
	statisticsTableName := models.Statistics{}.TableName()
	if err := dbEnv.DbMap.SelectOne(&statistics, "SELECT * FROM "+statisticsTableName+" WHERE user_id=$1", user.ID); err != nil {
		t.Errorf("Failed to retrieve statistics: %v", err)
		return
	}

	if !reflect.DeepEqual(expectedStatistics, statistics) {
		t.Errorf("Expected statistics %+v, but got %+v", expectedStatistics, &statistics)
	}
}
