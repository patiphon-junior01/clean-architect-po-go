package routes

import (
	"intern-api/configs"
	authhandler "intern-api/internal/auth/handler"
	authrepo "intern-api/internal/auth/repository"
	authusecase "intern-api/internal/auth/usecase"
	"intern-api/middleware"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterAuthRoutes(router *gin.Engine, db *gorm.DB, env *configs.Env) {
	repository := authrepo.NewRepository(db)
	usecase := authusecase.NewUsecase(
		repository,
		env.JWTSecret,
		env.AccessTokenExpireSeconds,
		env.RefreshTokenExpireSeconds,
	)
	handler := authhandler.NewHandler(usecase)

	auth := router.Group("/auth")
	auth.Use(middleware.AuthRateLimit(env))

	auth.POST("/register", handler.Register)
	auth.POST("/login", handler.Login)
	auth.POST("/refresh-token", handler.RefreshToken)
	auth.GET("/me", middleware.AuthMiddleware(env.JWTSecret), handler.Me)
}
