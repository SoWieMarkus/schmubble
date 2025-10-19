package services

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/server/internal/events"
	"github.com/SoWieMarkus/schmubble/server/testlib"

	testRepos "github.com/SoWieMarkus/schmubble/server/testlib/repositories"
)

func TestUserService_NewUserService(t *testing.T) {
	events := &testlib.MockEventBus{}
	userRepository := testRepos.NewMockUserRepository()
	authentication := testlib.NewMockAuthenticationManager()
	friendRepository := testRepos.NewMockFriendshipRepository()

	userService := NewUserService(authentication, events, userRepository, friendRepository)
	if userService == nil {
		panic("Failed to create UserService")
	}
	if userService.events != events {
		t.Errorf("Expected events to be set correctly")
	}
	if userService.users == nil {
		t.Errorf("Expected users to be set correctly")
	}
}

func TestUserService_Register(t *testing.T) {
	tests := []struct {
		name     string
		seeding  []testRepos.UserSeeding
		username string
		email    string
		password string
		wantErr  bool
	}{
		{
			name:     "Successful registration",
			username: "newuser",
			email:    "newuser@example.com",
			password: "StrongPass1!",
			wantErr:  false,
		},
		{
			name: "Registration different email",
			seeding: []testRepos.UserSeeding{
				{
					Email:    "existinguser@example.com",
					Username: "existinguser",
				},
			},
			username: "anotheruser",
			email:    "anotheruser@example.com",
			password: "StrongPass1!",
			wantErr:  false,
		},
		{
			name: "Registration existing email",
			seeding: []testRepos.UserSeeding{
				{
					Email:    "existinguser@example.com",
					Username: "existinguser",
				},
			},
			username: "anotheruser",
			email:    "existinguser@example.com",
			password: "StrongPass1!",
			wantErr:  true,
		},
		{
			name: "Registration existing username",
			seeding: []testRepos.UserSeeding{
				{
					Email:    "existinguser@example.com",
					Username: "existinguser",
				},
			},
			username: "existinguser",
			email:    "anotheruser@example.com",
			password: "StrongPass1!",
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			eventsBus := &testlib.MockEventBus{}
			userRepository := testRepos.NewMockUserRepository()
			friendRepository := testRepos.NewMockFriendshipRepository()
			authentication := testlib.NewMockAuthenticationManager()

			userRepository.Seed(tt.seeding...)

			userService := NewUserService(authentication, eventsBus, userRepository, friendRepository)

			token, err := userService.Register(tt.username, tt.email, tt.password)
			if (err != nil) != tt.wantErr {
				t.Errorf("UserService.Register() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr {
				return
			}
			if token == nil {
				t.Errorf("Expected token to be returned, got nil")
			}

			newUserId := int64(len(tt.seeding) + 1)
			expectedToken, err := authentication.CreateToken(newUserId)
			if err != nil {
				t.Fatalf("Failed to create expected token: %v", err)
			}

			if *token != *expectedToken {
				t.Errorf("Expected token to be %q, got %q", *expectedToken, *token)
			}

			user, err := userRepository.GetUserByEmail(tt.email)
			if err != nil {
				t.Fatalf("Failed to retrieve newly registered user: %v", err)
			}
			if user == nil {
				t.Fatalf("Expected newly registered user to exist, got nil")
			}
			if user.Email != tt.email {
				t.Errorf("Expected email to be %q, got %q", tt.email, user.Email)
			}
			if user.Password == tt.password {
				t.Errorf("Expected password to be hashed, but it matches the plain password")
			}

			profile, err := userRepository.GetProfileByUserId(newUserId)
			if err != nil {
				t.Fatalf("Failed to retrieve user profile: %v", err)
			}
			if profile == nil {
				t.Fatalf("Expected user profile to be created, got nil")
			}
			if profile.DisplayName != tt.username {
				t.Errorf("Expected display name to be %q, got %q", tt.username, profile.DisplayName)
			}

			statistics, err := userRepository.GetStatisticsByUserId(newUserId)
			if err != nil {
				t.Fatalf("Failed to retrieve user statistics: %v", err)
			}
			if statistics == nil {
				t.Fatalf("Expected user statistics to be created, got nil")
			}

			// Verify that UserCreated event was published
			publishedEvents := eventsBus.GetPublishedEvents()
			if len(publishedEvents) == 0 {
				t.Errorf("Expected at least one event to be published, got none")
			}

			if event, ok := publishedEvents[0].(events.UserCreated); !ok {
				t.Errorf("Expected event of type UserCreated, got %T", publishedEvents[0])
			} else if event.UserID != newUserId {
				t.Errorf("Expected UserCreated event with UserID %d, got %d", newUserId, event.UserID)
			}
		})
	}
}

func TestUserService_DeleteUser(t *testing.T) {
	tests := []struct {
		name           string
		seeding        []testRepos.UserSeeding
		userToDeleteId int64
		wantErr        bool
	}{
		{
			name: "Successful deletion",
			seeding: []testRepos.UserSeeding{
				{
					Email:    "userToDelete@example.com",
					Username: "userToDelete",
				},
			},
			userToDeleteId: 1,
			wantErr:        false,
		},
		{
			name:           "Deletion of non-existing user",
			seeding:        []testRepos.UserSeeding{},
			userToDeleteId: 999,
			wantErr:        true,
		},
		{
			name: "Deletion with multiple users",
			seeding: []testRepos.UserSeeding{
				{
					Email:    "user1@example.com",
					Username: "user1",
				},
				{
					Email:    "user2@example.com",
					Username: "user2",
				},
			},
			userToDeleteId: 2,
			wantErr:        false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			eventsBus := &testlib.MockEventBus{}
			userRepository := testRepos.NewMockUserRepository()
			friendRepository := testRepos.NewMockFriendshipRepository()
			authentication := testlib.NewMockAuthenticationManager()

			userRepository.Seed(tt.seeding...)
			userService := NewUserService(authentication, eventsBus, userRepository, friendRepository)

			err := userService.DeleteUser(tt.userToDeleteId)
			if (err != nil) != tt.wantErr {
				t.Errorf("UserService.DeleteUser() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr {
				return
			}

			// Verify delete user called
			if !userRepository.DeleteUserCalledWith[tt.userToDeleteId] {
				t.Errorf("Expected DeleteUser to be called with user ID %d", tt.userToDeleteId)
			}

			// Verify delete friendships called
			if !friendRepository.DeleteFriendshipsByUserIdCalledWith[tt.userToDeleteId] {
				t.Errorf("Expected DeleteFriendshipsByUserId to be called with user ID %d", tt.userToDeleteId)
			}

			// Verify that UserDeleted event was published
			publishedEvents := eventsBus.GetPublishedEvents()
			if len(publishedEvents) == 0 {
				t.Errorf("Expected at least one event to be published, got none")
			}

			if event, ok := publishedEvents[0].(events.UserDeleted); !ok {
				t.Errorf("Expected event of type UserDeleted, got %T", publishedEvents[0])
			} else if event.UserID != tt.userToDeleteId {
				t.Errorf("Expected UserDeleted event with UserID %d, got %d", tt.userToDeleteId, event.UserID)
			}
		})
	}
}
