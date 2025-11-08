package repository

import "github.com/SoWieMarkus/schmubble/assets/avatars"

type EmbedRepository struct{}

func NewEmbedRepository() *EmbedRepository {
	return &EmbedRepository{}
}

func (r *EmbedRepository) GetAvatar(name string) ([]byte, error) {
	return avatars.GetAvatar(name)
}
func (r *EmbedRepository) GetAvailableAvatars() []string {
	return avatars.GetAvailableAvatars()
}
