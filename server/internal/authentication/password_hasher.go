package authentication

import "golang.org/x/crypto/bcrypt"

type PasswordHasher interface {
	Hash(password string) (*string, error)
	Compare(encryptedPassword, password string) bool
}

type BcryptHasher struct{}

func NewBcryptHasher() *BcryptHasher {
	return &BcryptHasher{}
}

// Hash a string using bcrypt
func (BcryptHasher) Hash(password string) (*string, error) {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	hashedPassword := string(hashedBytes)
	return &hashedPassword, nil
}

// Compare if a hashed string matches another one
func (BcryptHasher) Compare(hashedPassword, password string) bool {
	if err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password)); err != nil {
		return false
	}
	return true
}
