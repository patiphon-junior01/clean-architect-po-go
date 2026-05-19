package routes

import (
	"log"
	"strings"

	"intern-api/configs"
	uploadhandler "intern-api/internal/uploads/handler"
	uploadservice "intern-api/internal/uploads/service"
	uploadusecase "intern-api/internal/uploads/usecase"
	"intern-api/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterUploadRoutes(router *gin.Engine, env *configs.Env) {
	uploader := newUploader(env)
	usecase := uploadusecase.NewUsecase(uploader)
	handler := uploadhandler.NewHandler(usecase)

	uploads := router.Group("/uploads")
	uploads.Use(middleware.AuthMiddleware(env.JWTSecret))
	uploads.Use(middleware.UploadRateLimit(env))

	uploads.POST("/file", handler.UploadFile)
}

func newUploader(env *configs.Env) uploadusecase.Uploader {
	switch strings.ToLower(env.UploadProvider) {
	case "r2":
		return uploadservice.NewR2Uploader(
			env.R2Endpoint,
			env.R2Region,
			env.R2AccessKeyID,
			env.R2SecretAccessKey,
			env.R2Bucket,
			env.R2PublicBaseURL,
			env.R2ObjectPrefix,
		)
	case "mock":
		return uploadservice.NewMockUploader(env.UploadMockBaseURL)
	default:
		log.Printf("unknown UPLOAD_PROVIDER=%s, fallback to mock uploader", env.UploadProvider)
		return uploadservice.NewMockUploader(env.UploadMockBaseURL)
	}
}
