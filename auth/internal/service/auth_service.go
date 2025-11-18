package service

import (
	"MyMessenger/auth/config"
	"MyMessenger/auth/internal/repository"
	"MyMessenger/auth/pkg/hash"
	"MyMessenger/auth/pkg/jwt"
	"errors"
)

type AuthService struct {
	repo *repository.UserRepository
	cfg  *config.Config
}

func NewAuthService(repo *repository.UserRepository, cfg *config.Config) *AuthService {
	return &AuthService{repo: repo, cfg: cfg}
}

func (s *AuthService) Register(username, password string) error {
	_, err := s.repo.GetByUsername(username)
	if err == nil {
		return errors.New("user exists")
	}

	hash, _ := hash.HashPassword(password)
	return s.repo.CreateUser(username, hash)
}

func (s *AuthService) Login(username, password string) (string, error) {
	user, err := s.repo.GetByUsername(username)
	if err != nil {
		return "", errors.New("user not found")
	}

	if !hash.CheckPassword(password, user.PasswordHash) {
		return "", errors.New("invalid password")
	}

	token, err := jwt.GenerateToken(user.ID, s.cfg.JWT_KEY)
	return token, err
}
