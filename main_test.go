package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		city  string
		count int
		want  int
	}{
		{"moscow", 0, 0},
		{"moscow", 1, 1},
		{"tula", 2, 2},
		{"moscow", 100, min(100, len(cafeList["moscow"]))},
	}

	for _, v := range requests {

		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", fmt.Sprintf("/cafe?city=%v&count=%v", v.city, v.count), nil)
		handler.ServeHTTP(response, req)
		body := strings.TrimSpace(response.Body.String())
		if body == "" {
			assert.Equal(t, v.want, 0)
			continue
		}
		assert.Equal(t, v.want, len(strings.Split(body, ",")))
	}

}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string // передаваемое значение search
		wantCount int    // ожидаемое количество кафе в ответе
	}{
		{"фасоль", 0},
		{"вилка", 1},
		{"кофе", 2},
	}

	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", fmt.Sprintf("/cafe?city=moscow&search=%v", v.search), nil)
		handler.ServeHTTP(response, req)
		assert.Equal(t, http.StatusOK, response.Code)
		body := strings.TrimSpace(response.Body.String())
		if body == "" {
			assert.Equal(t, v.wantCount, 0)
			continue
		}
		cafe := strings.Split(body, ",")
		assert.Equal(t, v.wantCount, len(cafe))
		for _, name := range cafe {
			assert.Contains(t, strings.ToLower(name), strings.ToLower(v.search))
		}
	}
}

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
