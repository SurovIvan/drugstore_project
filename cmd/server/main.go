package main

import (
	"github.com/SurovIvan/drustore_project/internal/database"
	"github.com/SurovIvan/drustore_project/internal/handler"
	"github.com/SurovIvan/drustore_project/internal/repository"
	"github.com/SurovIvan/drustore_project/internal/service"
	"github.com/joho/godotenv"
	"log"
	"os"
)

// @title Pharmacy Reservation API
// @version 1.0
// @description API for searching and reserving medicines in city pharmacies.
// @host localhost:8080
// @BasePath /api
// @schemes http
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Введите "Bearer {токен}"
func main() {
	_ = godotenv.Load()

	db := database.Connect()
	repos := repository.NewRepository(db)
	services := service.NewService(repos)
	handlers := handler.NewHandler(services)

	router := handlers.InitRoutes()

	port := os.Getenv("PORT")
	log.Fatal(router.Run(":" + port))
}
