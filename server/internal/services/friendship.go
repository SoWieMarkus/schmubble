package services

import "github.com/SoWieMarkus/schmubble/server/internal/events"

type FriendshipService struct {
	events events.EventBusInterface
}

func NewFriendshipService(eventsBus events.EventBusInterface) *FriendshipService {
	return &FriendshipService{
		events: eventsBus,
	}
}
