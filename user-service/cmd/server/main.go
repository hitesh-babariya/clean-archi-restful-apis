package main

import (
	"log"

	"github.com/hitesh-babariya/clean-archi-restful-apis/user/internal/delivery/http"
	"github.com/hitesh-babariya/clean-archi-restful-apis/user/internal/infrastructure/db"
	"github.com/hitesh-babariya/clean-archi-restful-apis/user/internal/repository"
	"github.com/hitesh-babariya/clean-archi-restful-apis/user/internal/usecase"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()

	dbConn, err := db.NewPostgres()
	if err != nil {
		log.Fatal(err)
	}

	userRepo := repository.NewUserRepository(dbConn)
	userUC := usecase.NewUserUsecase(userRepo)

	handler := http.NewUserHandler(userUC)

	app.Post("/users", handler.CreateUser)
	app.Get("/users/:id", handler.GetUser)

	log.Fatal(app.Listen(":8001"))
}
