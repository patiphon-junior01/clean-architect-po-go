package handler

import (
	"errors"
	"net/http"
	"strconv"

	"intern-api/dto"
	todousecase "intern-api/internal/todos/usecase"
	"intern-api/middleware"
	"intern-api/utils"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	usecase todousecase.Usecase
}

func NewHandler(usecase todousecase.Usecase) *Handler {
	return &Handler{usecase: usecase}
}

func (h *Handler) List(c *gin.Context) {
	userID, ok := middleware.CurrentUserID(c)
	if !ok {
		utils.Unauthorized(c, "invalid authenticated user")
		return
	}

	page, perPage, ok := parsePagination(c)
	if !ok {
		return
	}

	items, total, err := h.usecase.List(userID, page, perPage)
	if err != nil {
		utils.InternalError(c)
		return
	}

	utils.SuccessWithMeta(c, http.StatusOK, items, utils.NewPaginationMeta(page, perPage, total))
}

func (h *Handler) Get(c *gin.Context) {
	userID, ok := middleware.CurrentUserID(c)
	if !ok {
		utils.Unauthorized(c, "invalid authenticated user")
		return
	}

	todoID, ok := parseTodoID(c)
	if !ok {
		return
	}

	item, err := h.usecase.Get(userID, todoID)
	if errors.Is(err, todousecase.ErrTodoNotFound) {
		utils.NotFound(c, "todo not found")
		return
	}
	if err != nil {
		utils.InternalError(c)
		return
	}

	utils.Success(c, http.StatusOK, item)
}

func (h *Handler) Create(c *gin.Context) {
	userID, ok := middleware.CurrentUserID(c)
	if !ok {
		utils.Unauthorized(c, "invalid authenticated user")
		return
	}

	var req dto.CreateTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, err)
		return
	}

	item, err := h.usecase.Create(userID, req)
	if errors.Is(err, todousecase.ErrTitleIsRequired) {
		utils.BadRequest(c, "title is required")
		return
	}
	if err != nil {
		utils.InternalError(c)
		return
	}

	utils.Success(c, http.StatusCreated, item)
}

func (h *Handler) Update(c *gin.Context) {
	userID, ok := middleware.CurrentUserID(c)
	if !ok {
		utils.Unauthorized(c, "invalid authenticated user")
		return
	}

	todoID, ok := parseTodoID(c)
	if !ok {
		return
	}

	var req dto.UpdateTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, err)
		return
	}

	item, err := h.usecase.Update(userID, todoID, req)
	if errors.Is(err, todousecase.ErrTodoNotFound) {
		utils.NotFound(c, "todo not found")
		return
	}
	if errors.Is(err, todousecase.ErrTitleIsRequired) || errors.Is(err, todousecase.ErrNoUpdateFields) {
		utils.BadRequest(c, err.Error())
		return
	}
	if err != nil {
		utils.InternalError(c)
		return
	}

	utils.Success(c, http.StatusOK, item)
}

func (h *Handler) Delete(c *gin.Context) {
	userID, ok := middleware.CurrentUserID(c)
	if !ok {
		utils.Unauthorized(c, "invalid authenticated user")
		return
	}

	todoID, ok := parseTodoID(c)
	if !ok {
		return
	}

	err := h.usecase.Delete(userID, todoID)
	if errors.Is(err, todousecase.ErrTodoNotFound) {
		utils.NotFound(c, "todo not found")
		return
	}
	if err != nil {
		utils.InternalError(c)
		return
	}

	utils.Success(c, http.StatusOK, gin.H{"deleted": true})
}

func parseTodoID(c *gin.Context) (uint, bool) {
	value, err := strconv.ParseUint(c.Param("todoId"), 10, 64)
	if err != nil || value == 0 {
		utils.BadRequest(c, "invalid todo id")
		return 0, false
	}
	return uint(value), true
}

func parsePagination(c *gin.Context) (int, int, bool) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		utils.BadRequest(c, "page must be greater than or equal to 1")
		return 0, 0, false
	}

	perPage, err := strconv.Atoi(c.DefaultQuery("perPage", "10"))
	if err != nil || perPage < 1 {
		utils.BadRequest(c, "perPage must be greater than or equal to 1")
		return 0, 0, false
	}
	if perPage > 100 {
		utils.BadRequest(c, "perPage must be less than or equal to 100")
		return 0, 0, false
	}

	return page, perPage, true
}
