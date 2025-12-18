package sqlc

import (
	"context"
	"database/sql"
	"time"
)

type User struct {
	ID   int32
	Name string
	Dob  time.Time
}

type CreateUserParams struct {
	Name string
	Dob  string
}

type Queries struct {
	db *sql.DB
}

func New(db *sql.DB) *Queries {
	return &Queries{db: db}
}

func (q *Queries) CreateUser(ctx context.Context, arg CreateUserParams) (User, error) {
	row := q.db.QueryRowContext(ctx, "INSERT INTO users(name,dob) VALUES($1,$2) RETURNING id,name,dob", arg.Name, arg.Dob)
	var u User
	err := row.Scan(&u.ID, &u.Name, &u.Dob)
	return u, err
}

func (q *Queries) GetUser(ctx context.Context, id int32) (User, error) {
	row := q.db.QueryRowContext(ctx, "SELECT id,name,dob FROM users WHERE id=$1", id)
	var u User
	err := row.Scan(&u.ID, &u.Name, &u.Dob)
	return u, err
}