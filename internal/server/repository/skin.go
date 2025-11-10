package repository

import "github.com/SoWieMarkus/schmubble/assets/skins"

type Skin interface {
	GetSkin(name string) ([]byte, error)
	GetAvailableSkins() []string
}

type skinRepository struct{}

func NewSkinRepository() Skin {
	return &skinRepository{}
}

func (r *skinRepository) GetSkin(name string) ([]byte, error) {
	return skins.GetSkin(name)
}

func (r *skinRepository) GetAvailableSkins() []string {
	return skins.GetAvailableSkins()
}
