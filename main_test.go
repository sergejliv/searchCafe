package main

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}
func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	requests := []struct {
		city  string
		count int
		want  int
	}{
		{"moscow", 0, 0},
		{"moscow", 1, 1},
		{"moscow", 2, 2},
		{"moscow", 100, 5},
		{"tula", 0, 0},
		{"tula", 1, 1},
		{"tula", 2, 2},
		{"tula", 100, 3},
	}
	for _, req := range requests {
		// Создаем URL с параметрами
		url := "/cafe?city=" + req.city + "&count=" + strconv.Itoa(req.count)
		request := httptest.NewRequest("GET", url, nil)
		response := httptest.NewRecorder()

		// Вызываем обработчик
		handler.ServeHTTP(response, request)

		// Проверяем статус код с require
		require.Equal(t, http.StatusOK, response.Code)

		// Получаем тело ответа и удаляем лишние пробелы
		responseBody := strings.TrimSpace(response.Body.String())

		// Если ожидаем 0 кафе, проверяем что строка пустая
		if req.want == 0 {
			require.Empty(t, responseBody,
				"При count=0 должна возвращаться пустая строка")
			continue
		}

		// Разбиваем строку кафе на слайс
		cafes := strings.Split(responseBody, ",")

		// Проверяем количество возвращенных кафе
		require.Equal(t, req.want, len(cafes),
			"Для city=%s count=%d ожидалось %d кафе, но получено %d",
			req.city, req.count, req.want, len(cafes))
	}
}
func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		city      string
		search    string
		wantCount int
	}{
		{"moscow", "фасоль", 0},
		{"moscow", "кофе", 2},
		{"moscow", "вилка", 1},
		{"tula", "фасоль", 0},
		{"tula", "кофе", 0},
		{"tula", "вилка", 0},
	}

	for _, req := range requests {
		url := "/cafe?city=" + req.city + "&search=" + req.search
		request := httptest.NewRequest("GET", url, nil)
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		require.Equal(t, http.StatusOK, response.Code)

		responseBody := strings.TrimSpace(response.Body.String())

		if req.wantCount == 0 {
			require.Empty(t, responseBody)
			continue
		}

		cafes := strings.Split(responseBody, ",")
		require.Equal(t, req.wantCount, len(cafes))

		// Проверяем содержание искомой строки в каждом кафе
		for _, cafe := range cafes {
			cafe = strings.TrimSpace(cafe)
			found := strings.Contains(
				strings.ToLower(cafe),
				strings.ToLower(req.search),
			)
			require.True(t, found, "Кафе '%s' должно содержать '%s'", cafe, req.search)
		}
	}
}
