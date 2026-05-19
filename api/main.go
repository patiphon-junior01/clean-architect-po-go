package main

import (
	"log"

	"intern-api/configs"
	"intern-api/middleware"
	"intern-api/models"
	"intern-api/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	env := configs.LoadEnv()

	db, err := configs.ConnectDB(env)
	if err != nil {
		log.Fatalf("connect database failed: %v", err)
	}

	if err := db.AutoMigrate(&models.User{}, &models.Todo{}); err != nil {
		log.Fatalf("auto migrate failed: %v", err)
	}

	router := gin.Default()
	router.Use(middleware.RequestID())
	router.Use(middleware.GlobalRateLimit(env))

	routes.RegisterAuthRoutes(router, db, env)
	routes.RegisterTodoRoutes(router, db, env)
	routes.RegisterUploadRoutes(router, env)

	if err := router.Run(":" + env.AppPort); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
