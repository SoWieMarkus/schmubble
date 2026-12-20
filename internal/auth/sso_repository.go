package auth

import (
	"context"
	"fmt"

	"github.com/SoWieMarkus/schmubble/internal/platform/store"
)

// UserBySSO finds the account that is linked to a user of the login provider.
func (r *SQLRepository) UserBySSO(ctx context.Context, issuer, subject string) (User, error) {
	u, err := r.st.GetUserByIdentity(ctx, store.GetUserByIdentityParams{Issuer: issuer, Subject: subject})
	if store.IsNotFound(err) {
		return User{}, errUserNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("get user by identity: %w", err)
	}
	return toUser(u), nil
}

// CreateSSOUser creates an account without a password.
func (r *SQLRepository) CreateSSOUser(ctx context.Context, nu NewUser, issuer, subject string) (User, error) {
	var user User
	err := r.st.InTx(ctx, func(q *store.Queries) error {
		u, err := q.CreateUser(ctx, store.CreateUserParams{
			Username:    nu.Username,
			DisplayName: nu.DisplayName,
			Locale:      nu.Locale,
		})
		if store.IsUniqueViolation(err) {
			return ErrUsernameTaken
		}
		if err != nil {
			return fmt.Errorf("create user: %w", err)
		}
		user = toUser(u)
		if err := q.CreateIdentity(ctx, store.CreateIdentityParams{UserID: u.ID, Issuer: issuer, Subject: subject}); err != nil {
			return fmt.Errorf("create identity: %w", err)
		}
		return nil
	})
	return user, err
}

func (r *SQLRepository) LinkSSO(ctx context.Context, userID int64, issuer, subject string) error {
	err := r.st.CreateIdentity(ctx, store.CreateIdentityParams{UserID: userID, Issuer: issuer, Subject: subject})
	if store.IsUniqueViolation(err) {
		return ErrSSOAlreadyLinked
	}
	if err != nil {
		return fmt.Errorf("create identity: %w", err)
	}
	return nil
}

func (r *SQLRepository) UnlinkSSO(ctx context.Context, userID int64) error {
	if err := r.st.DeleteIdentity(ctx, userID); err != nil {
		return fmt.Errorf("delete identity: %w", err)
	}
	return nil
}

func (r *SQLRepository) HasSSO(ctx context.Context, userID int64) (bool, error) {
	n, err := r.st.CountIdentities(ctx, userID)
	if err != nil {
		return false, fmt.Errorf("count identities: %w", err)
	}
	return n > 0, nil
}
