package repository

import (
	"context"
	models "todolist/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TaskRepository struct {
	db *pgxpool.Pool
}

func NewTaskRepository(db *pgxpool.Pool) *TaskRepository {
	return &TaskRepository{db: db}
}

func (r *TaskRepository) Create(ctx context.Context, task *models.Task) error {

	query := `
		INSERT INTO task(name,description,status)
		VALUES ($1,$2,$3) RETURNING ID`

	return r.db.QueryRow(
		ctx, query, task.NAME, task.DESCRIPTION, task.STATUS).
		Scan(&task.ID)
}
