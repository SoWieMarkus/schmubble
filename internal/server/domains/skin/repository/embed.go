package repository

import "github.com/SoWieMarkus/schmubble/assets/skins"

type EmbedRepository struct{}

func NewEmbedRepository() *EmbedRepository {
	return &EmbedRepository{}
}

// --- Implementation of Repository interface ---
func (r *EmbedRepository) GetSkin(name string) ([]byte, error) {
	return skins.GetSkin(name)
}

func (r *EmbedRepository) GetAvailableSkins() []string {
	return skins.GetAvailableSkins()
}
