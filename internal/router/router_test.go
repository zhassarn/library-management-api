package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	"library-management-api/internal/storage"
)

type apiBody struct {
	StatusCode   int             `json:"statusCode"`
	IsSuccess    bool            `json:"isSuccess"`
	Result       json.RawMessage `json:"result"`
	ErrorCode    *string         `json:"errorCode"`
	ErrorMessage *string         `json:"errorMessage"`
}

func newTestHandler() http.Handler {
	store := storage.NewMemoryStorage()
	storage.Seed(store)
	return New(store)
}

func doRequest(t *testing.T, h http.Handler, method, path, body string) (*httptest.ResponseRecorder, apiBody) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var parsed apiBody
	if err := json.Unmarshal(rec.Body.Bytes(), &parsed); err != nil {
		t.Fatalf("JSON жауап күтілді: %v, body=%s", err, rec.Body.String())
	}
	return rec, parsed
}

func TestGetBooksHandler(t *testing.T) {
	h := newTestHandler()
	rec, body := doRequest(t, h, http.MethodGet, "/api/books", "")
	if rec.Code != http.StatusOK || !body.IsSuccess || body.StatusCode != 200 {
		t.Fatalf("200 күтілді, алынды %d", rec.Code)
	}
	var books []map[string]any
	if err := json.Unmarshal(body.Result, &books); err != nil || len(books) != 5 {
		t.Fatalf("5 кітап күтілді: %v", err)
	}
}

func TestCreateBookHandler(t *testing.T) {
	h := newTestHandler()
	rec, body := doRequest(t, h, http.MethodPost, "/api/books",
		`{"title":"Learning Go","author":"Jon Bodner","year":2021,"genre":"IT","totalCopies":2}`)
	if rec.Code != http.StatusCreated || !body.IsSuccess {
		t.Fatalf("201 күтілді, алынды %d", rec.Code)
	}
}

func TestInvalidJSONHandler(t *testing.T) {
	h := newTestHandler()
	rec, body := doRequest(t, h, http.MethodPost, "/api/books", `{"title": "Bad",`)
	if rec.Code != http.StatusBadRequest || body.ErrorCode == nil || *body.ErrorCode != "INVALID_JSON" {
		t.Fatalf("400 INVALID_JSON күтілді, алынды %d", rec.Code)
	}
}

func TestBorrowConflictHandler(t *testing.T) {
	h := newTestHandler()
	rec, _ := doRequest(t, h, http.MethodPost, "/api/loans", `{"bookId":5,"readerId":1}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("201 күтілді, алынды %d", rec.Code)
	}
	rec, body := doRequest(t, h, http.MethodPost, "/api/loans", `{"bookId":5,"readerId":2}`)
	if rec.Code != http.StatusConflict || *body.ErrorCode != "BOOK_NOT_AVAILABLE" {
		t.Fatalf("409 BOOK_NOT_AVAILABLE күтілді, алынды %d", rec.Code)
	}
}

func TestRoutingErrors(t *testing.T) {
	h := newTestHandler()
	rec, _ := doRequest(t, h, http.MethodGet, "/api/unknown", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("404 күтілді, алынды %d", rec.Code)
	}
	rec, _ = doRequest(t, h, http.MethodPatch, "/api/books/1", "")
	if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") == "" {
		t.Fatalf("405 күтілді, алынды %d", rec.Code)
	}
	rec, _ = doRequest(t, h, http.MethodGet, "/api/books/abc", "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("400 күтілді, алынды %d", rec.Code)
	}
}

func TestConcurrentBorrow(t *testing.T) {
	h := newTestHandler()
	_, body := doRequest(t, h, http.MethodPost, "/api/books",
		`{"title":"Concurrency","author":"Tester","year":2024,"genre":"IT","totalCopies":3}`)
	var book struct {
		ID int `json:"id"`
	}
	_ = json.Unmarshal(body.Result, &book)

	readers := make([]int, 0, 10)
	for i := 0; i < 10; i++ {
		email := "user" + string(rune('a'+i)) + "@test.kz"
		_, rb := doRequest(t, h, http.MethodPost, "/api/readers",
			`{"firstName":"U","lastName":"T","email":"`+email+`","age":20}`)
		var reader struct {
			ID int `json:"id"`
		}
		_ = json.Unmarshal(rb.Result, &reader)
		readers = append(readers, reader.ID)
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	created := 0
	for _, readerID := range readers {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodPost, "/api/loans",
				strings.NewReader(`{"bookId":`+strconv.Itoa(book.ID)+`,"readerId":`+strconv.Itoa(id)+`}`))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code == http.StatusCreated {
				mu.Lock()
				created++
				mu.Unlock()
			}
		}(readerID)
	}
	wg.Wait()
	if created != 3 {
		t.Fatalf("тек 3 беру сәтті болуы керек, алынды %d", created)
	}
}
