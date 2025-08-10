package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// GET / — отдаём index.html из корня проекта
func Index(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	http.ServeFile(w, r, "index.html")
}

// POST /upload — читаем файл только из поля "myFile"
func Upload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// обязательно multipart/form-data
	if err := r.ParseMultipartForm(10 << 20); err != nil { // 10 MB
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// читаем РОВНО из "myFile"
	file, header, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "file field 'myFile' not found: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// читаем входные данные
	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	input := string(data)

	// автоопределение и конвертация
	result, convErr := service.DetectAndConvert(input)
	if convErr != nil {
		http.Error(w, convErr.Error(), http.StatusInternalServerError)
		return
	}

	// сохраняем результат в локальный файл
	now := time.Now().UTC().Format(time.RFC3339Nano)
	safeNow := strings.ReplaceAll(now, ":", "-")

	ext := filepath.Ext(header.Filename)
	// если исходный файл без расширения — сделаем .txt для наглядности
	if ext == "" {
		ext = ".txt"
	}
	outName := fmt.Sprintf("result_%s%s", safeNow, ext)

	outFile, err := os.OpenFile(outName, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer outFile.Close()

	if _, err := io.WriteString(outFile, result); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// отдаём результат в ответе
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(result))
}
