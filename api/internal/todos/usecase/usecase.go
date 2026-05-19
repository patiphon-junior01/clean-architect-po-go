package usecase

import (
	"errors"
	"strings"

	"intern-api/dto"
	todorepo "intern-api/internal/todos/repository"
	"intern-api/models"

	"gorm.io/gorm"
)

var (
	ErrTodoNotFound    = errors.New("todo not found")
	ErrTitleIsRequired = errors.New("title is required")
	ErrNoUpdateFields  = errors.New("no update fields")
)

type Usecase interface {
	List(userID uint, page int, perPage int) ([]dto.TodoResponse, int64, error)
	Get(userID uint, todoID uint) (*dto.TodoResponse, error)
	Create(userID uint, req dto.CreateTodoRequest) (*dto.TodoResponse, error)
	Update(userID uint, todoID uint, req dto.UpdateTodoRequest) (*dto.TodoResponse, error)
	Delete(userID uint, todoID uint) error
}

type usecase struct {
	repo todorepo.Repository
}

func NewUsecase(repo todorepo.Repository) Usecase {
	return &usecase{repo: repo}
}

func (u *usecase) List(userID uint, page int, perPage int) ([]dto.TodoResponse, int64, error) {
	offset := (page - 1) * perPage

	total, err := u.repo.CountByUser(userID)
	if err != nil {
		return nil, 0, err
	}

	todos, err := u.repo.ListByUser(userID, perPage, offset)
	if err != nil {
		return nil, 0, err
	}

	items := make([]dto.TodoResponse, 0, len(todos))
	for _, todo := range todos {
		items = append(items, toTodoResponse(&todo))
	}
	return items, total, nil
}

func (u *usecase) Get(userID uint, todoID uint) (*dto.TodoResponse, error) {
	todo, err := u.findOwnedTodo(userID, todoID)
	if err != nil {
		return nil, err
	}

	item := toTodoResponse(todo)
	return &item, nil
}

func (u *usecase) Create(userID uint, req dto.CreateTodoRequest) (*dto.TodoResponse, error) {
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		return nil, ErrTitleIsRequired
	}

	todo := &models.Todo{
		UserID:      userID,
		Title:       req.Title,
		Description: req.Description,
		IsDone:      false,
	}
	if err := u.repo.Create(todo); err != nil {
		return nil, err
	}

	item := toTodoResponse(todo)
	return &item, nil
}

func (u *usecase) Update(userID uint, todoID uint, req dto.UpdateTodoRequest) (*dto.TodoResponse, error) {
	if req.Title == nil && req.Description == nil && req.IsDone == nil {
		return nil, ErrNoUpdateFields
	}

	todo, err := u.findOwnedTodo(userID, todoID)
	if err != nil {
		return nil, err
	}

	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		if title == "" {
			return nil, ErrTitleIsRequired
		}
		todo.Title = title
	}
	if req.Description != nil {
		todo.Description = *req.Description
	}
	if req.IsDone != nil {
		todo.IsDone = *req.IsDone
	}

	if err := u.repo.Update(todo); err != nil {
		return nil, err
	}

	item := toTodoResponse(todo)
	return &item, nil
}

func (u *usecase) Delete(userID uint, todoID uint) error {
	todo, err := u.findOwnedTodo(userID, todoID)
	if err != nil {
		return err
	}
	return u.repo.Delete(todo)
}

func (u *usecase) findOwnedTodo(userID uint, todoID uint) (*models.Todo, error) {
	todo, err := u.repo.FindByID(todoID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrTodoNotFound
	}
	if err != nil {
		return nil, err
	}
	if todo.UserID != userID {
		return nil, ErrTodoNotFound
	}
	return todo, nil
}

func toTodoResponse(todo *models.Todo) dto.TodoResponse {
	return dto.TodoResponse{
		ID:          todo.ID,
		UserID:      todo.UserID,
		Title:       todo.Title,
		Description: todo.Description,
		IsDone:      todo.IsDone,
		CreatedAt:   todo.CreatedAt,
		UpdatedAt:   todo.UpdatedAt,
	}
}
