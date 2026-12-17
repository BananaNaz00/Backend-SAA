package controllers

import (
	"io"
	"myapp/models"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/labstack/echo/v5"
)

const fotoLahanDir = "Foto Lahan"

func GetLahan(c *echo.Context) error {
	result, err := models.GetLahan()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": err.Error()})
	}
	return c.JSON(http.StatusOK, result)
}

func GetLahanAvailable(c *echo.Context) error {
	result, err := models.GetLahanAvailable()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": err.Error()})
	}
	return c.JSON(http.StatusOK, result)
}

func CreateLahan(c *echo.Context) error {
	var input models.InputLahan

	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"message": "Format data JSON salah: " + err.Error(),
		})
	}

	result, err := models.CreateLahan(input)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, result)
}

func GetLahanById(c *echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": err.Error()})
	}

	result, err := models.GetLahanById(id)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": err.Error()})
	}

	return c.JSON(http.StatusOK, result)
}

func UpdateLahan(c *echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"message": err.Error()})
	}

	var req models.InputLahan
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"message": err.Error(),
		})
	}

	result, err := models.UpdateLahan(id, req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": err.Error()})
	}

	return c.JSON(http.StatusOK, result)
}

func UploadFotoLahan(c *echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"message": "id lahan tidak valid",
		})
	}

	fileFoto, err := c.FormFile("fotoLahan")
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"message": "file fotoLahan wajib diunggah",
		})
	}

	ext := strings.ToLower(filepath.Ext(fileFoto.Filename))
	allowedExt := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".webp": true,
	}
	if !allowedExt[ext] {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"message": "format foto tidak didukung",
		})
	}

	if err := os.MkdirAll(fotoLahanDir, 0755); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"message": err.Error(),
		})
	}

	fotoLama, err := models.GetFotoLahanLama(id)
	if err == nil && fotoLama != "" {
		oldPath := filepath.Join(fotoLahanDir, fotoLama) // DIGANTI: pakai fotoLahanDir
		if _, statErr := os.Stat(oldPath); statErr == nil {
			_ = os.Remove(oldPath)
		}
	}
	cleanName := filepath.Base(fileFoto.Filename)
	namaFileBaru := strconv.Itoa(id) + "_" + cleanName
	dstPath := filepath.Join(fotoLahanDir, namaFileBaru) // DIGANTI: pakai fotoLahanDir

	src, err := fileFoto.Open()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"message": err.Error(),
		})
	}
	defer src.Close()

	dst, err := os.Create(dstPath)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"message": err.Error(),
		})
	}
	defer dst.Close()

	if _, err = io.Copy(dst, src); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"message": err.Error(),
		})
	}

	result, err := models.UploadFotoLahan(id, namaFileBaru)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"message": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, result)
}

func GetFotoLahan(c *echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"message": "id lahan tidak valid",
		})
	}

	namaFile, err := models.GetFotoLahanLama(id)
	if err != nil || namaFile == "" {
		return c.JSON(http.StatusNotFound, map[string]string{
			"message": "foto lahan tidak ditemukan",
		})
	}

	filePath := filepath.Join(fotoLahanDir, namaFile)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return c.JSON(http.StatusNotFound, map[string]string{
			"message": "file foto tidak ada di server",
		})
	}

	return c.File(filePath)
}

func DeleteLahan(c *echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": err.Error()}) // DIPERBAIKI: gunakan StatusBadRequest dan format JSON map konsisten
	}

	result, err := models.DeleteLahan(id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": err.Error()})
	}

	return c.JSON(http.StatusOK, result)
}
