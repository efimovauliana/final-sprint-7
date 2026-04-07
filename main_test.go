package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"fmt"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)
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
func TestCafeWhenNotOk(t *testing.T)  {
    handler := http.HandlerFunc(mainHandle)

    requests := []string{
        "/cafe",
        "/cafe?city=omsk",
        "/cafe?city=tula&count=na",
    }
    
    for _, v := range requests {
        response := httptest.NewRecorder()
        req := httptest.NewRequest("GET", v, nil)

        handler.ServeHTTP(response, req)

        assert.Equal(t, http.StatusBadRequest, response.Code)

        switch v {
        case "/cafe", "/cafe?city=omsk":
            assert.Equal(t, "unknown city", strings.TrimSpace(response.Body.String()))
        case "/cafe?city=tula&count=na":
            assert.Equal(t, "incorrect count", strings.TrimSpace(response.Body.String()))
        }
    }
}
func TestCafeCount(t *testing.T) {
    handler := http.HandlerFunc(mainHandle)

    requests := []struct {
        count int   // передаваемое значение count
        want  int   // ожидаемое количество кафе в ответе
    }{
        {0, 0},
        {1, 1},
        {2, 2},
        {100, 100},
    }

    for _, v := range requests {
        expected := min(v.count, len(cafeList["moscow"])) // Ожидаем

        url := fmt.Sprintf("/cafe?city=moscow&count=%d", v.count)
        req := httptest.NewRequest("GET", url, nil)
        
        response := httptest.NewRecorder()
        handler.ServeHTTP(response, req)

        require.Equal(t, http.StatusOK, response.Code)
        // Парсим
        str := strings.TrimSpace(response.Body.String())
        
        if str == "" {
            assert.Equal(t, expected, 0)
            continue
        }

        answer := strings.Split(str, ",")
        count := len(answer)
        assert.Equal(t, expected, count)
    }
}
func TestCafeSearch(t *testing.T) {
    handler := http.HandlerFunc(mainHandle)

    requests := []struct {
        search    string   // передаваемое значение search 
        wantCount int      // ожидаемое количество кафе в ответе
    }{
        {"фасоль", 0},
        {"кофе", 2},
        {"вилка", 1},
    }

    for _, v := range requests {

        url := fmt.Sprintf("/cafe?city=moscow&search=%s", v.search)
        req := httptest.NewRequest("GET", url, nil)

        response := httptest.NewRecorder()
        handler.ServeHTTP(response, req)

        require.Equal(t, http.StatusOK, response.Code)

        str := strings.TrimSpace(response.Body.String())
        
        if str == "" {
            assert.Equal(t, v.wantCount, 0)
            continue
        }
        answer := strings.Split(str, ",")

        assert.Equal(t, v.wantCount, len(answer))

        for _, cafe := range answer {
            assert.True(t, strings.Contains(strings.ToLower(cafe), strings.ToLower(v.search)))
        }
    }
}