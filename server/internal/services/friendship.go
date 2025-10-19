package services

import "github.com/SoWieMarkus/schmubble/server/internal/events"

type FriendshipService struct {
	events events.EventBusInterface
}

func NewFriendshipService(eventsBus events.EventBusInterface) *FriendshipService {
	service := &FriendshipService{
		events: eventsBus,
	}
	return service
}
