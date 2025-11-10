package repository

import "github.com/SoWieMarkus/schmubble/assets/avatars"

type Avatar interface {
	GetAvatar(name string) ([]byte, error)
	GetAvailableAvatars() []string
}

type avatarRepository struct{}

func NewAvatarRepository() Avatar {
	return &avatarRepository{}
}

func (r *avatarRepository) GetAvatar(name string) ([]byte, error) {
	return avatars.GetAvatar(name)
}

func (r *avatarRepository) GetAvailableAvatars() []string {
	return avatars.GetAvailableAvatars()
}
