package routes

import (
	"intern-api/configs"
	todohandler "intern-api/internal/todos/handler"
	todorepo "intern-api/internal/todos/repository"
	todousecase "intern-api/internal/todos/usecase"
	"intern-api/middleware"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterTodoRoutes(router *gin.Engine, db *gorm.DB, env *configs.Env) {
	repository := todorepo.NewRepository(db)
	usecase := todousecase.NewUsecase(repository)
	handler := todohandler.NewHandler(usecase)

	todos := router.Group("/todos")
	todos.Use(middleware.AuthMiddleware(env.JWTSecret))

	todos.GET("", handler.List)
	todos.GET("/:todoId", handler.Get)
	todos.POST("", handler.Create)
	todos.PUT("/:todoId", handler.Update)
	todos.DELETE("/:todoId", handler.Delete)
}
