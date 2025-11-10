package seeders

import (
	"context"
	"log/slog"

	"github.com/SoWieMarkus/schmubble/internal/server/models"
	"github.com/SoWieMarkus/schmubble/internal/server/repository"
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
	authentication := repository.NewAuthenticationRepository(db)

	admin, err := authentication.GetUserByUsername(s.config.AdminUsername)
	if err != nil {
		return err
	}
	// Admin user already exists
	if admin != nil {
		slog.Info("Admin user already exists")
		return nil
	}

	hashedPassword, err := s.hasher.Hash(s.config.AdminPassword)
	if err != nil {
		return err
	}

	// Create admin user
	adminUser := &models.User{
		Username: s.config.AdminUsername,
		Password: *hashedPassword,
		UserRole: models.UserRoleAdmin,
	}

	profile := &models.Profile{
		DisplayName: s.config.AdminUsername,
		Avatar:      "default",
		Elo:         500,
		Online:      false,
	}

	if err := authentication.CreateUser(adminUser, profile); err != nil {
		return err
	}

	slog.Info("Admin user created", "username", s.config.AdminUsername)
	return nil
}
