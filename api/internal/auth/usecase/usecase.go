package usecase

import (
	"errors"
	"time"

	"intern-api/dto"
	authrepo "intern-api/internal/auth/repository"
	"intern-api/models"
	"intern-api/utils"

	"gorm.io/gorm"
)

var (
	ErrEmailAlreadyExists  = errors.New("email already exists")
	ErrInvalidCredential   = errors.New("invalid email or password")
	ErrUserNotFound        = errors.New("user not found")
	ErrInvalidRefreshToken = errors.New("invalid refresh token")
)

type Usecase interface {
	Register(req dto.RegisterRequest) (*dto.UserResponse, error)
	Login(req dto.LoginRequest) (*dto.AuthTokenResponse, error)
	RefreshToken(refreshToken string) (*dto.AuthTokenResponse, error)
	GetMe(userID uint) (*dto.UserResponse, error)
}

type usecase struct {
	repo                     authrepo.Repository
	jwtSecret                string
	accessTokenExpiresIn     time.Duration
	refreshTokenExpiresIn    time.Duration
	accessTokenExpiresInSec  int64
	refreshTokenExpiresInSec int64
}

func NewUsecase(repo authrepo.Repository, jwtSecret string, accessTokenExpiresInSec int, refreshTokenExpiresInSec int) Usecase {
	return &usecase{
		repo:                     repo,
		jwtSecret:                jwtSecret,
		accessTokenExpiresIn:     time.Duration(accessTokenExpiresInSec) * time.Second,
		refreshTokenExpiresIn:    time.Duration(refreshTokenExpiresInSec) * time.Second,
		accessTokenExpiresInSec:  int64(accessTokenExpiresInSec),
		refreshTokenExpiresInSec: int64(refreshTokenExpiresInSec),
	}
}

func (u *usecase) Register(req dto.RegisterRequest) (*dto.UserResponse, error) {
	if _, err := u.repo.FindByEmail(req.Email); err == nil {
		return nil, ErrEmailAlreadyExists
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	passwordHash, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: passwordHash,
	}
	if err := u.repo.Create(user); err != nil {
		return nil, err
	}

	return toUserResponse(user), nil
}

func (u *usecase) Login(req dto.LoginRequest) (*dto.AuthTokenResponse, error) {
	user, err := u.repo.FindByEmail(req.Email)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrInvalidCredential
	}
	if err != nil {
		return nil, err
	}
	if !utils.CheckPasswordHash(req.Password, user.PasswordHash) {
		return nil, ErrInvalidCredential
	}

	accessToken, err := utils.GenerateToken(user.ID, user.Email, utils.TokenTypeAccess, u.jwtSecret, u.accessTokenExpiresIn)
	if err != nil {
		return nil, err
	}
	refreshToken, err := utils.GenerateToken(user.ID, user.Email, utils.TokenTypeRefresh, u.jwtSecret, u.refreshTokenExpiresIn)
	if err != nil {
		return nil, err
	}

	return &dto.AuthTokenResponse{
		AccessToken:      accessToken,
		RefreshToken:     refreshToken,
		TokenType:        "Bearer",
		ExpiresIn:        u.accessTokenExpiresInSec,
		RefreshExpiresIn: u.refreshTokenExpiresInSec,
	}, nil
}

func (u *usecase) RefreshToken(refreshToken string) (*dto.AuthTokenResponse, error) {
	claims, err := utils.ParseToken(refreshToken, u.jwtSecret)
	if err != nil {
		return nil, ErrInvalidRefreshToken
	}
	if err := utils.RequireTokenType(claims, utils.TokenTypeRefresh); err != nil {
		return nil, ErrInvalidRefreshToken
	}

	accessToken, err := utils.GenerateToken(claims.UserID, claims.Email, utils.TokenTypeAccess, u.jwtSecret, u.accessTokenExpiresIn)
	if err != nil {
		return nil, err
	}

	return &dto.AuthTokenResponse{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		ExpiresIn:   u.accessTokenExpiresInSec,
	}, nil
}

func (u *usecase) GetMe(userID uint) (*dto.UserResponse, error) {
	user, err := u.repo.FindByID(userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	return toUserResponse(user), nil
}

func toUserResponse(user *models.User) *dto.UserResponse {
	return &dto.UserResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}
