package services

import (
	"todolist/dto"
	"todolist/repository"
)

type AuthService interface {
	Login(email, password string) (*dto.LoginResponse, error)
}

type authService struct {
	userRepo repository.UserMasterRepository
}

func NewAuthService(userRepo repository.UserMasterRepository) AuthService {
	return &authService{userRepo: userRepo}
}

func (s *authService) Login(email, password string) (*dto.LoginResponse, error) {

	return &dto.LoginResponse{
		JwtToken: "",
		Username: "",
	}, nil
}
