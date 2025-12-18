package routes

import (
	"database/sql"

	"github.com/gofiber/fiber/v2"

	"go-user-age-api/db/sqlc"
	"go-user-age-api/internal/handler"
	"go-user-age-api/internal/repository"
)

func Register(app *fiber.App, db *sql.DB) {
	q := sqlc.New(db)
	repo := &repository.UserRepository{Q: q}
	h := &handler.Handler{Repo: repo}

	app.Get("/users/:id", h.GetUser)
}