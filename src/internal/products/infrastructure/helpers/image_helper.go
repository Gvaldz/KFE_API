package helpers

import (
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const uploadDir = "uploads/products"

var allowedExtensions = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".webp": true,
}

func SaveProductImage(c *gin.Context, file *multipart.FileHeader) (string, error) {
	const maxSize = 5 << 20 
	if file.Size > maxSize {
		return "", fmt.Errorf("la imagen supera el tamaño máximo permitido de 5MB")
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !allowedExtensions[ext] {
		return "", fmt.Errorf("formato no permitido. Usa: .jpg, .jpeg, .png o .webp")
	}

	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		return "", fmt.Errorf("no se pudo crear el directorio de subida: %w", err)
	}

	newFileName := fmt.Sprintf("%s%s", uuid.New().String(), ext)
	dst := filepath.Join(uploadDir, newFileName)

	if err := c.SaveUploadedFile(file, dst); err != nil {
		return "", fmt.Errorf("error al guardar la imagen en el servidor: %w", err)
	}

	return "/" + filepath.ToSlash(dst), nil
}

func DeleteProductImage(imageURL string) {
	if imageURL == "" {
		return
	}
	filePath := strings.TrimPrefix(imageURL, "/")
	_ = os.Remove(filePath)
}
