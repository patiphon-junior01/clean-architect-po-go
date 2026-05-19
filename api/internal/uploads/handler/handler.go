package handler

import (
	"errors"
	"net/http"

	uploadservice "intern-api/internal/uploads/service"
	uploadusecase "intern-api/internal/uploads/usecase"
	"intern-api/utils"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	usecase uploadusecase.Usecase
}

func NewHandler(usecase uploadusecase.Usecase) *Handler {
	return &Handler{usecase: usecase}
}

func (h *Handler) UploadFile(c *gin.Context) {
	fileHeader, err := c.FormFile("file")
	if err != nil || fileHeader == nil {
		utils.BadRequest(c, "file is required")
		return
	}

	item, err := h.usecase.UploadFile(c.Request.Context(), fileHeader)
	if errors.Is(err, uploadservice.ErrInvalidR2Config) {
		utils.Error(c, http.StatusInternalServerError, "UPLOAD_CONFIG_INVALID", "upload provider config is incomplete")
		return
	}
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "UPLOAD_FAILED", "failed to upload file")
		return
	}

	utils.Success(c, http.StatusOK, item)
}
