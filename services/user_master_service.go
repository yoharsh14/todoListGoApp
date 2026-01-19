package services

import (
	"context"
	"errors"
	models "todolist/models"
	"todolist/repository"

	"github.com/jackc/pgx/v5"
)

var ErrUserIdEmpty = errors.New("Invalid or UserId empty")

type UserMasterService struct {
	repo *repository.UserMasterRepository
}

func NewUserMasterService(repo *repository.UserMasterRepository) *UserMasterService {
	return &UserMasterService{repo}
}

func (s *UserMasterService) Create(ctx context.Context, user *models.UserMaster) error {
	// business rules live here
	// if task.TaskId == 0 {
	// 	return ErrTaskIdEmpty
	// }
	return s.repo.Create(ctx, user)
}

func (s *UserMasterService) FindByUserId(ctx context.Context, userId string) (pgx.Row, error) {
	// business rules live here
	// if task.TaskId == 0 {
	// 	return ErrTaskIdEmpty
	// }
	return s.repo.Find(ctx, userId)
}
