package repository

type Repository interface {
	GetAvatar(name string) ([]byte, error)
	GetAvailableAvatars() []string
}
