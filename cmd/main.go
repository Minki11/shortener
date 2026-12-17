package main

import (
	"log"
	"shortener/internal/app"
	"shortener/internal/database"
	"shortener/internal/logger"

	"github.com/joho/godotenv"

	_ "shortener/docs"
)

// @title           URL Shortener API
// @version         0.1
// @description     Сервис для сокращения ссылок с авторизацией по JWT.
// @host            localhost:8080
// @BasePath        /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Введите токен в формате: Bearer <ваш_токен>
func main() {
	logger.Init()

	// Загружаем .env, для локального использования(не docker)
	if err := godotenv.Load(); err != nil {
		log.Printf("Error .env not found: %v", err)
	}

	db, err := database.Connect()
	if err != nil {
		log.Fatalf("Error DB: %v", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("failed to close db: %v", err)
		}
	}()

	rdb := database.ConnectRedis()

	api := app.New(db, rdb)

	api.Run()
}
