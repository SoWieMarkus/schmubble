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

	userService := NewUserService(authentication, events, userRepository)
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
			authentication := testlib.NewMockAuthenticationManager()

			userRepository.Seed(tt.seeding...)

			userService := NewUserService(authentication, eventsBus, userRepository)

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
			authentication := testlib.NewMockAuthenticationManager()

			userRepository.Seed(tt.seeding...)
			userService := NewUserService(authentication, eventsBus, userRepository)

			err := userService.DeleteUser(tt.userToDeleteId)
			if (err != nil) != tt.wantErr {
				t.Errorf("UserService.DeleteUser() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr {
				return
			}

			// Verify user is deleted
			deletedUser, err := userRepository.GetUserById(tt.userToDeleteId)
			if err == nil {
				t.Errorf("Expected user to be deleted, got %v", deletedUser)
			}
		})
	}

}
