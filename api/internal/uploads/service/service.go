package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"intern-api/dto"
)

var ErrInvalidR2Config = errors.New("r2 config is incomplete")

type MockUploader struct {
	baseURL string
}

func NewMockUploader(baseURL string) *MockUploader {
	return &MockUploader{baseURL: strings.TrimRight(baseURL, "/")}
}

func (u *MockUploader) Upload(_ context.Context, fileHeader *multipart.FileHeader) (*dto.UploadResponse, error) {
	contentType, err := detectContentType(fileHeader)
	if err != nil {
		return nil, err
	}

	generatedFileName := generatedFileName(fileHeader.Filename)
	return &dto.UploadResponse{
		FileName:    fileHeader.Filename,
		FileURL:     u.baseURL + "/" + generatedFileName,
		ContentType: contentType,
		Size:        fileHeader.Size,
		Provider:    "mock",
	}, nil
}

type R2Uploader struct {
	endpoint        string
	region          string
	accessKeyID     string
	secretAccessKey string
	bucket          string
	publicBaseURL   string
	objectPrefix    string
}

func NewR2Uploader(endpoint string, region string, accessKeyID string, secretAccessKey string, bucket string, publicBaseURL string, objectPrefix string) *R2Uploader {
	return &R2Uploader{
		endpoint:        endpoint,
		region:          region,
		accessKeyID:     accessKeyID,
		secretAccessKey: secretAccessKey,
		bucket:          bucket,
		publicBaseURL:   strings.TrimRight(publicBaseURL, "/"),
		objectPrefix:    strings.Trim(strings.TrimSpace(objectPrefix), "/"),
	}
}

func (u *R2Uploader) Upload(ctx context.Context, fileHeader *multipart.FileHeader) (*dto.UploadResponse, error) {
	if err := u.validate(); err != nil {
		return nil, err
	}

	file, err := fileHeader.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()

	contentType, err := detectContentTypeFromFile(file)
	if err != nil {
		return nil, err
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}

	cfg := aws.Config{
		Region:      u.region,
		Credentials: aws.NewCredentialsCache(credentials.NewStaticCredentialsProvider(u.accessKeyID, u.secretAccessKey, "")),
	}

	client := s3.NewFromConfig(cfg, func(options *s3.Options) {
		options.BaseEndpoint = aws.String(u.endpoint)
		options.UsePathStyle = true
	})

	key := u.objectKey(fileHeader.Filename)
	_, err = client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(u.bucket),
		Key:         aws.String(key),
		Body:        file,
		ContentType: aws.String(contentType),
	})
	if err != nil {
		return nil, err
	}

	return &dto.UploadResponse{
		FileName:    fileHeader.Filename,
		FileURL:     u.fileURL(key),
		ContentType: contentType,
		Size:        fileHeader.Size,
		Provider:    "r2",
	}, nil
}

func (u *R2Uploader) validate() error {
	if u.endpoint == "" || u.region == "" || u.accessKeyID == "" || u.secretAccessKey == "" || u.bucket == "" {
		return ErrInvalidR2Config
	}
	return nil
}

func (u *R2Uploader) objectKey(originalName string) string {
	now := time.Now()
	parts := []string{
		u.objectPrefix,
		now.Format("2006"),
		now.Format("01"),
		now.Format("02"),
		generatedFileName(originalName),
	}

	nonEmpty := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			nonEmpty = append(nonEmpty, part)
		}
	}
	return strings.Join(nonEmpty, "/")
}

func (u *R2Uploader) fileURL(key string) string {
	if u.publicBaseURL != "" {
		return u.publicBaseURL + "/" + key
	}
	return key
}

func detectContentType(fileHeader *multipart.FileHeader) (string, error) {
	file, err := fileHeader.Open()
	if err != nil {
		return "", err
	}
	defer file.Close()

	return detectContentTypeFromFile(file)
}

func detectContentTypeFromFile(file multipart.File) (string, error) {
	buffer := make([]byte, 512)
	n, err := file.Read(buffer)
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	if n == 0 {
		return "application/octet-stream", nil
	}
	return http.DetectContentType(buffer[:n]), nil
}

func generatedFileName(originalName string) string {
	return fmt.Sprintf("%s-%s", newUUID(), safeFileName(originalName))
}

func safeFileName(originalName string) string {
	name := filepath.Base(originalName)
	name = strings.ReplaceAll(name, " ", "-")

	var builder strings.Builder
	for _, char := range name {
		if char >= 'a' && char <= 'z' ||
			char >= 'A' && char <= 'Z' ||
			char >= '0' && char <= '9' ||
			char == '.' || char == '_' || char == '-' {
			builder.WriteRune(char)
		}
	}

	if builder.Len() == 0 {
		return "file"
	}
	return builder.String()
}

func newUUID() string {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}

	bytes[6] = (bytes[6] & 0x0f) | 0x40
	bytes[8] = (bytes[8] & 0x3f) | 0x80

	return fmt.Sprintf(
		"%s-%s-%s-%s-%s",
		hex.EncodeToString(bytes[0:4]),
		hex.EncodeToString(bytes[4:6]),
		hex.EncodeToString(bytes[6:8]),
		hex.EncodeToString(bytes[8:10]),
		hex.EncodeToString(bytes[10:16]),
	)
}
