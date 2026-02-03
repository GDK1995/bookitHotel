package services

import (
	"io"
	"mime/multipart"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

type UploadPhotoService interface {
	SaveFile(file multipart.File, header *multipart.FileHeader) (string, error)
}

type uploadPhotoService struct {
	direction string
}

func NewUploadPhotoService(direction string) UploadPhotoService {
	return &uploadPhotoService{direction: direction}
}

func (s *uploadPhotoService) SaveFile(file multipart.File, header *multipart.FileHeader) (string, error) {
	if err := os.MkdirAll(s.direction, 0755); err != nil {
		return "", err
	}

	filename := uuid.New().String() + filepath.Ext(header.Filename)
	path := filepath.Join(s.direction, filename)

	dst, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		return "", err
	}

	return "http://localhost:5052/uploads/" + filename, nil
}
