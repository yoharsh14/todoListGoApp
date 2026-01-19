package repository

import (
	"context"
	"errors"
	models "todolist/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

var ErrInHashingPassword = errors.New("Error in creating the password hash")

type UserMasterRepository struct {
	db *pgxpool.Pool
}

func NewUserMasterRepository(db *pgxpool.Pool) *UserMasterRepository {
	return &UserMasterRepository{db: db}
}

func (r *UserMasterRepository) Create(ctx context.Context, user *models.UserMaster) error {

	query := `
		INSERT INTO user_master(name,password)
		VALUES ($1,$2) RETURNING ID`
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), 4)
	if err != nil {
		return ErrInHashingPassword
	}
	return r.db.QueryRow(
		ctx, query, user.NAME, string(hashedPassword)).
		Scan(&user.ID)
}

func (r *UserMasterRepository) Find(ctx context.Context, userId string) (pgx.Row, error) {

	query := `SELECT * FROM USER_MASTER WHERE ID=($1)`

	return r.db.QueryRow(
		ctx, query, userId), nil
}
