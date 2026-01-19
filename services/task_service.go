package services

import (
	"context"
	"errors"
	models "todolist/models"
	"todolist/repository"
)

var ErrTaskIdEmpty = errors.New("Invalid or taskId empty")

type TaskService struct {
	repo *repository.TaskRepository
}

func NewTaskService(repo *repository.TaskRepository) *TaskService {
	return &TaskService{repo}
}

func (s *TaskService) CreateTask(ctx context.Context, task *models.Task) error {
	// business rules live here
	// if task.TaskId == 0 {
	// 	return ErrTaskIdEmpty
	// }
	return s.repo.Create(ctx, task)
}
