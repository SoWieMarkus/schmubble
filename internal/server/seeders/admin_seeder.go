package seeders

import (
	"context"
	"database/sql"
	"log/slog"
	"time"

	authModels "github.com/SoWieMarkus/schmubble/internal/server/domains/authentication/models"
	profileModels "github.com/SoWieMarkus/schmubble/internal/server/domains/profile/models"
	"github.com/SoWieMarkus/schmubble/internal/shared/config"
	"github.com/SoWieMarkus/schmubble/internal/shared/db"
	"github.com/SoWieMarkus/schmubble/internal/shared/security"
)

type AdminSeeder struct {
	config *config.AdminConfig
	hasher security.PasswordHasher
}

func NewAdminSeeder(config *config.AdminConfig) *AdminSeeder {
	return &AdminSeeder{
		config: config,
		hasher: security.NewBcryptHasher(),
	}
}

func (s *AdminSeeder) Seed(ctx context.Context, db *db.Database) error {
	var count int64

	err := db.SelectOne(&count, "SELECT COUNT(*) FROM "+authModels.User{}.TableName()+" WHERE username = $1", s.config.AdminUsername)
	if err != nil {
		return err
	}

	if count > 0 {
		return nil
	}

	hashedPassword, err := s.hasher.Hash(s.config.AdminPassword)
	if err != nil {
		return err
	}

	transaction, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err := transaction.Rollback(); err != nil && err != sql.ErrTxDone {
			slog.Error("failed to rollback transaction", "error", err)
		}
	}()

	// Create admin user
	adminUser := &authModels.User{
		Username:  s.config.AdminUsername,
		Password:  *hashedPassword,
		UserRole:  authModels.UserRoleAdmin,
		CreatedAt: time.Now(),
	}

	if err := transaction.Insert(adminUser); err != nil {
		return err
	}

	profile := &profileModels.Profile{
		UserID:      adminUser.ID,
		DisplayName: s.config.AdminUsername,
		Avatar:      "default",
		Elo:         500,
		Online:      false,
		CreatedAt:   time.Now(),
	}

	if err := transaction.Insert(profile); err != nil {
		return err
	}

	return transaction.Commit()
}
