package services

import (
	"todolist/repository"
)

type LoginService struct {
	repo *repository.UserMasterRepository
}

func NewLoginService(repo *repository.UserMasterRepository) *LoginService {
	return &LoginService{repo: repo}
}

func (ls *LoginService) Login() {

}
