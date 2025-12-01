package storage

import (
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"
	"time"
)

type LocalStorage struct {
	BasePath string
}

func NewLocalStorage(basePath string) *LocalStorage {
	// Pastikan foldernya ada
	if _, err := os.Stat(basePath); os.IsNotExist(err) {
		os.MkdirAll(basePath, os.ModePerm)
	}
	return &LocalStorage{BasePath: basePath}
}

// SaveFile menyimpan file upload dan mengembalikan path lengkapnya
func (s *LocalStorage) SaveFile(file *multipart.FileHeader) (string, error) {
	// Generate nama file unik
	timestamp := time.Now().UnixNano()
	ext := filepath.Ext(file.Filename)
	newName := fmt.Sprintf("%d%s", timestamp, ext)

	fullPath := filepath.Join(s.BasePath, newName)

	// Simpan file
	if err := os.MkdirAll(s.BasePath, os.ModePerm); err != nil {
		return "", err
	}

	if err := saveUploadedFile(file, fullPath); err != nil {
		return "", err
	}

	return fullPath, nil
}

// saveUploadedFile memindahkan file dari memori ke disk
func saveUploadedFile(file *multipart.FileHeader, dst string) error {
	src, err := file.Open()
	if err != nil {
		return err
	}
	defer src.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = out.ReadFrom(src)
	return err
}
