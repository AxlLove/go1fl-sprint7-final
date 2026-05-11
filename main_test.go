package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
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

		require.Equal(t, v.status, response.Code)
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

		require.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeCount(t *testing.T) {
	city := "moscow"
	cityCafeList, ok := cafeList[city]
	if !ok {
		t.Fatalf("%s is not a cafe list", city)
	}

	handler := http.HandlerFunc(mainHandle)

	u, err := url.Parse("/cafe")
	if err != nil {
		t.Fatal(err)
	}

	q := u.Query()
	q.Set("city", city)

	requests := []struct {
		count int
		want  int
	}{
		{
			count: 0,
			want:  0,
		},
		{
			count: 1,
			want:  1,
		},
		{
			count: 2,
			want:  min(len(cityCafeList), 2),
		},
		{
			count: 100,
			want:  min(len(cityCafeList), 100),
		},
	}

	for _, v := range requests {
		response := httptest.NewRecorder()
		q.Set("count", strconv.Itoa(v.count))
		u.RawQuery = q.Encode()

		req := httptest.NewRequest("GET", u.String(), nil)
		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code)

		bodyStr := strings.TrimSpace(response.Body.String())

		var cafes []string
		if bodyStr != "" {
			cafes = strings.Split(bodyStr, ",")
		}
		assert.Equal(t, v.want, len(cafes), "Ожидалось %d кафе, но получено %d", v.want, len(cafes))
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	u, err := url.Parse("/cafe")
	if err != nil {
		t.Fatal(err)
	}

	q := u.Query()
	q.Set("city", "moscow")

	requests := []struct {
		search    string
		wantCount int
	}{
		{
			search:    "фасоль",
			wantCount: 0,
		},
		{
			search:    "Кофе",
			wantCount: 2,
		},
		{
			search:    "вилка",
			wantCount: 1,
		},
	}

	for _, v := range requests {
		response := httptest.NewRecorder()
		q.Set("search", v.search)
		u.RawQuery = q.Encode()
		req := httptest.NewRequest("GET", u.String(), nil)
		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code)

		bodyStr := strings.TrimSpace(response.Body.String())

		var cafes []string
		if bodyStr != "" {
			cafes = strings.Split(bodyStr, ",")
		}

		assert.Equal(t, v.wantCount, len(cafes))

		for _, cafe := range cafes {
			assert.Contains(t, strings.ToLower(cafe), strings.ToLower(v.search), "Кафе '%s' должно содержать строку поиска '%s'", cafe, v.search)
		}
	}

}
