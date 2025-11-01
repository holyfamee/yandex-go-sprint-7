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

func parseCafeList(body string) []string {
	body = strings.TrimSpace(body)
	if body == "" {
		return []string{}
	}
	parts := strings.Split(body, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	totalInMoscow := len(cafeList["moscow"])

	requests := []struct {
		count int
		want  int
	}{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 2, want: 2},
		{count: 100, want: totalInMoscow},
	}

	for _, tc := range requests {
		url := "/cafe?city=moscow&count=" + strconv.Itoa(tc.count)
		resp := httptest.NewRecorder()
		req := httptest.NewRequest("GET", url, nil)

		handler.ServeHTTP(resp, req)

		require.Equal(t, http.StatusOK, resp.Code)

		got := len(parseCafeList(resp.Body.String()))
		assert.Equal(t, tc.want, got, "count=%d", tc.count)
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	type testCase struct {
		search    string
		wantCount int
	}

	requests := []testCase{
		{search: "фасоль", wantCount: 0},
		{search: "кофе", wantCount: 2},
		{search: "вилка", wantCount: 1},
	}

	for _, tc := range requests {
		url := "/cafe?city=moscow&search=" + tc.search
		resp := httptest.NewRecorder()
		req := httptest.NewRequest("GET", url, nil)

		handler.ServeHTTP(resp, req)

		require.Equal(t, http.StatusOK, resp.Code)

		items := parseCafeList(resp.Body.String())
		assert.Equal(t, tc.wantCount, len(items), "search=%q", tc.search)

		needle := strings.ToLower(tc.search)
		for _, name := range items {
			assert.Contains(t, strings.ToLower(name), needle, "search=%q name=%q", tc.search, name)
		}
	}
}
