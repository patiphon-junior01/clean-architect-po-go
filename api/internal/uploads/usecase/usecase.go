package usecase

import (
	"context"
	"mime/multipart"

	"intern-api/dto"
)

type Uploader interface {
	Upload(ctx context.Context, fileHeader *multipart.FileHeader) (*dto.UploadResponse, error)
}

type Usecase interface {
	UploadFile(ctx context.Context, fileHeader *multipart.FileHeader) (*dto.UploadResponse, error)
}

type usecase struct {
	uploader Uploader
}

func NewUsecase(uploader Uploader) Usecase {
	return &usecase{uploader: uploader}
}

func (u *usecase) UploadFile(ctx context.Context, fileHeader *multipart.FileHeader) (*dto.UploadResponse, error) {
	return u.uploader.Upload(ctx, fileHeader)
}
