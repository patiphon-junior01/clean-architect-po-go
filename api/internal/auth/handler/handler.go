package handler

import (
	"errors"
	"net/http"

	"intern-api/dto"
	authusecase "intern-api/internal/auth/usecase"
	"intern-api/middleware"
	"intern-api/utils"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	usecase authusecase.Usecase
}

func NewHandler(usecase authusecase.Usecase) *Handler {
	return &Handler{usecase: usecase}
}

func (h *Handler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, err)
		return
	}

	user, err := h.usecase.Register(req)
	if errors.Is(err, authusecase.ErrEmailAlreadyExists) {
		utils.Error(c, http.StatusConflict, "EMAIL_ALREADY_EXISTS", "email already exists")
		return
	}
	if err != nil {
		utils.InternalError(c)
		return
	}

	utils.Success(c, http.StatusCreated, user)
}

func (h *Handler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, err)
		return
	}

	tokens, err := h.usecase.Login(req)
	if errors.Is(err, authusecase.ErrInvalidCredential) {
		utils.Unauthorized(c, "invalid email or password")
		return
	}
	if err != nil {
		utils.InternalError(c)
		return
	}

	utils.Success(c, http.StatusOK, tokens)
}

func (h *Handler) RefreshToken(c *gin.Context) {
	var req dto.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, err)
		return
	}

	tokens, err := h.usecase.RefreshToken(req.RefreshToken)
	if errors.Is(err, authusecase.ErrInvalidRefreshToken) {
		utils.Unauthorized(c, "invalid refresh token")
		return
	}
	if err != nil {
		utils.InternalError(c)
		return
	}

	utils.Success(c, http.StatusOK, tokens)
}

func (h *Handler) Me(c *gin.Context) {
	userID, ok := middleware.CurrentUserID(c)
	if !ok {
		utils.Unauthorized(c, "invalid authenticated user")
		return
	}

	user, err := h.usecase.GetMe(userID)
	if errors.Is(err, authusecase.ErrUserNotFound) {
		utils.NotFound(c, "user not found")
		return
	}
	if err != nil {
		utils.InternalError(c)
		return
	}

	utils.Success(c, http.StatusOK, user)
}
