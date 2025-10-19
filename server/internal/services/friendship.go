package services

import "github.com/SoWieMarkus/schmubble/server/internal/events"

type FriendshipService struct {
	events events.EventBusInterface
}

func NewFriendshipService(eventsBus events.EventBusInterface) *FriendshipService {
	service := &FriendshipService{
		events: eventsBus,
	}

	userDeleteEvent := events.UserDeleted{}.Name()
	service.events.On(userDeleteEvent, func(e events.Event) {
		// TODO: Delete friendships associated with the deleted user
	})

	return service
}
