package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v2"

	httpDelivery "github.com/hitesh-babariya/clean-archi-restful-apis/order/internal/delivery/http"
	"github.com/hitesh-babariya/clean-archi-restful-apis/order/internal/infrastructure/db"
	"github.com/hitesh-babariya/clean-archi-restful-apis/order/internal/repository"
	"github.com/hitesh-babariya/clean-archi-restful-apis/order/internal/usecase"
)

func main() {
	// Initialize Fiber
	app := fiber.New(fiber.Config{
		AppName: "order-service",
	})

	// DB connection
	pgConn, err := db.NewPostgres()
	if err != nil {
		log.Fatalf("failed to connect db: %v", err)
	}
	defer pgConn.Close(app.Context())

	// Dependency injection
	orderRepo := repository.NewOrderRepository(pgConn)
	orderUsecase := usecase.NewOrderUsecase(orderRepo)
	orderHandler := httpDelivery.NewOrderHandler(orderUsecase)

	// Routes
	api := app.Group("/api")
	api.Post("/orders", orderHandler.CreateOrder)

	// Graceful shutdown
	go func() {
		if err := app.Listen(":8002"); err != nil {
			log.Printf("fiber stopped: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down order service...")
	_ = app.Shutdown()
}
