package services

import (
	"context"
	"errors"

	"github.com/Bushendra/hyderabad-home-tuitions/internal/models"
	"github.com/Bushendra/hyderabad-home-tuitions/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Register(ctx context.Context, user *models.User) error
}

type authService struct {
	userRepo repository.UserRepository
}

func NewAuthService(userRepo repository.UserRepository) AuthService {
	return &authService{
		userRepo: userRepo,
	}
}

func (s *authService) Register(ctx context.Context, user *models.User) error {

	existingUser, _ := s.userRepo.GetByEmail(ctx, user.Email)

	if existingUser != nil {
		return errors.New("email already exists")
	}

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(user.PasswordHash),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return err
	}

	user.PasswordHash = string(hash)

	return s.userRepo.Create(ctx, user)
}