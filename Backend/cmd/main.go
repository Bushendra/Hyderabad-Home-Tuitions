package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/Bushendra/hyderabad-home-tuitions/internal/config"
	"github.com/Bushendra/hyderabad-home-tuitions/internal/database"
	"github.com/Bushendra/hyderabad-home-tuitions/internal/handlers"
	"github.com/Bushendra/hyderabad-home-tuitions/internal/repository"
	"github.com/Bushendra/hyderabad-home-tuitions/internal/routes"
	"github.com/Bushendra/hyderabad-home-tuitions/internal/services"
)

func main() {

	cfg := config.LoadConfig()

	db := database.NewDatabase(cfg)
	defer db.Close()

	userRepo := repository.NewUserRepository(db)

	authService := services.NewAuthService(userRepo)

	authHandler := handlers.NewAuthHandler(authService)

	router := routes.SetupRouter(authHandler)

	serverAddress := ":" + cfg.Port

	fmt.Println("Server started on http://localhost" + serverAddress)

	err := http.ListenAndServe(serverAddress, router)

	if err != nil {
		log.Fatal(err)
	}
}