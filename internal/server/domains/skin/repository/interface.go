package repository

type Repository interface {
	GetSkin(name string) ([]byte, error)
	GetAvailableSkins() []string
}
