package main

import (
	"database/sql"
	"log"

	"github.com/gofiber/fiber/v2"
	_ "github.com/lib/pq"

	"go-user-age-api/internal/logger"
	"go-user-age-api/internal/routes"
)

func main() {
	logger.Init()

	db, err := sql.Open("postgres", "postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	app := fiber.New()
	routes.Register(app, db)

	log.Fatal(app.Listen(":3000"))
}