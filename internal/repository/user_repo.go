package repository

import (
	"context"
	"go-user-age-api/db/sqlc"
	"go-user-age-api/internal/models"
)

type UserRepository struct {
	Q *sqlc.Queries
}

func (r *UserRepository) Create(ctx context.Context, name string, dob string) (models.User, error) {
	u, err := r.Q.CreateUser(ctx, sqlc.CreateUserParams{Name: name, Dob: dob})
	if err != nil {
		return models.User{}, err
	}
	return models.User{ID: int(u.ID), Name: u.Name, DOB: u.Dob}, nil
}