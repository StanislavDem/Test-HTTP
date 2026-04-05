package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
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
		// временный вывод
        //fmt.Println(response.Body.String())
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
		// проверка кода ответа
		assert.Equal(t, v.status, response.Code)
		// проверка кода сообщения, убираем перевод строки
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
		// временный вывод
        //fmt.Println("Request:", v.request, "=>", strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeCount(t *testing.T) {
    handler := http.HandlerFunc(mainHandle)

    city := "moscow"
    total := len(cafeList[city])

    requests := []struct {
        count int // передаваемое значение count
        want  int // ожидаемое количество кафе в ответе
    }{
        {0, 0},             // count=0, не возвращается ни одного кафе
        {1, 1},             // count=1, возвращается одно кафе
        {2, 2},             // count=2, возвращается два кафе
        {100, total},       // count=100, возвращается минимум из общего количества кафе и 100
    }

    for _, v := range requests {
        t.Run("count="+strconv.Itoa(v.count), func(t *testing.T) {
            url := "/cafe?city=" + city + "&count=" + strconv.Itoa(v.count)
            response := httptest.NewRecorder()
            req := httptest.NewRequest("GET", url, nil)

            handler.ServeHTTP(response, req)

            assert.Equal(t, http.StatusOK, response.Code)

            body := strings.TrimSpace(response.Body.String())
            cafes := []string{}
            if body != "" {
                cafes = strings.Split(body, ",")
            }

            assert.Equal(t, v.want, len(cafes))
			
			// временный вывод
            //fmt.Printf("Request: %s - %d cafes: %v\n", url, len(cafes), cafes)
        })
    }
}

func TestCafeSearch(t *testing.T) {
    handler := http.HandlerFunc(mainHandle)
	
	city := "moscow"
	
	requests := []struct {
        search    string   // передаваемое значение search 
        wantCount int      // ожидаемое количество кафе в ответе
    }{
        {"фасоль", 0},	// в cafeList "moscow" нет "фасоль"
		{"кофе", 2},	// в cafeList "moscow" два "кофе"
		{"вилка", 1},	// в cafeList "moscow" одна "вилка"
    } 
	
	for _, v := range requests {
        t.Run("search="+v.search, func(t *testing.T) {
            url := "/cafe?city=" + city + "&search=" + v.search
            response := httptest.NewRecorder()
            req := httptest.NewRequest("GET", url, nil)

            handler.ServeHTTP(response, req)

            assert.Equal(t, http.StatusOK, response.Code)

            body := strings.TrimSpace(response.Body.String())
            cafes := []string{}
            if body != "" {
                cafes = strings.Split(body, ",")
            }

            // проверяем количество найденных кафе
            assert.Equal(t, v.wantCount, len(cafes))

            // проверяем, что каждое название содержит строку поиска, без учёта регистра
            for _, name := range cafes {
                assert.True(t,
                    strings.Contains(strings.ToLower(name), strings.ToLower(v.search)),
                    fmt.Sprintf("Cafe name %q does not contain search string %q", name, v.search),
                )
            }

            // временный вывод
            //fmt.Printf("Request: %s - %d cafes: %v\n", url, len(cafes), cafes)
        })
    }
}