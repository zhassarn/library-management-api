package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"library-management-api/internal/database"
	"library-management-api/internal/models"
	"library-management-api/internal/services"
)

const testSecret = "test-secret-key-with-at-least-32-characters"

type apiBody struct {
	StatusCode int             `json:"statusCode"`
	IsSuccess  bool            `json:"isSuccess"`
	Result     json.RawMessage `json:"result"`
	ErrorCode  *string         `json:"errorCode"`
}

func newOfflineHandler(t *testing.T) (http.Handler, *services.TokenManager) {
	t.Helper()
	db, err := database.OpenDSN("postgres://nobody:nothing@127.0.0.1:1/none?sslmode=disable&connect_timeout=1")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	tokens := services.NewTokenManager(testSecret, time.Hour)
	return New(db, tokens), tokens
}

func send(t *testing.T, h http.Handler, method, path, token, body string) (int, apiBody) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var parsed apiBody
	if err := json.Unmarshal(rec.Body.Bytes(), &parsed); err != nil {
		t.Fatalf("JSON жауап күтілді: %v (%s)", err, rec.Body.String())
	}
	if parsed.StatusCode != rec.Code {
		t.Fatalf("statusCode өрісі HTTP кодқа сәйкес емес: %d != %d", parsed.StatusCode, rec.Code)
	}
	return rec.Code, parsed
}

func code(b apiBody) string {
	if b.ErrorCode == nil {
		return ""
	}
	return *b.ErrorCode
}

func tokenFor(t *testing.T, tm *services.TokenManager, role string) string {
	t.Helper()
	token, _, err := tm.Generate(&models.User{ID: 1, Role: role})
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func TestHealthHandler(t *testing.T) {
	h, _ := newOfflineHandler(t)
	status, body := send(t, h, http.MethodGet, "/api/health", "", "")
	if status != http.StatusOK || !body.IsSuccess {
		t.Fatalf("200 күтілді, алынды %d", status)
	}
}

func TestHealthDBUnavailable(t *testing.T) {
	h, _ := newOfflineHandler(t)
	status, body := send(t, h, http.MethodGet, "/api/health/db", "", "")
	if status != http.StatusServiceUnavailable || code(body) != "DB_UNAVAILABLE" {
		t.Fatalf("503 DB_UNAVAILABLE күтілді, алынды %d %s", status, code(body))
	}
}

func TestProtectedRequiresToken(t *testing.T) {
	h, tm := newOfflineHandler(t)
	expired, _, _ := tm.GenerateAt(&models.User{ID: 1, Role: models.RoleAdmin}, time.Now().Add(-3*time.Hour))

	cases := []struct {
		token string
		code  string
	}{
		{"", "TOKEN_MISSING"},
		{"abc.def.ghi", "TOKEN_INVALID"},
		{expired, "TOKEN_EXPIRED"},
	}
	for _, c := range cases {
		status, body := send(t, h, http.MethodGet, "/api/books", c.token, "")
		if status != http.StatusUnauthorized || code(body) != c.code {
			t.Fatalf("401 %s күтілді, алынды %d %s", c.code, status, code(body))
		}
	}
}

func TestUserRoleForbidden(t *testing.T) {
	h, tm := newOfflineHandler(t)
	userToken := tokenFor(t, tm, models.RoleUser)
	requests := []struct{ method, path, body string }{
		{http.MethodPost, "/api/books", `{"title":"X","author":"Y","year":2020,"genre":"IT","totalCopies":1}`},
		{http.MethodDelete, "/api/books/1", ""},
		{http.MethodGet, "/api/readers", ""},
		{http.MethodPost, "/api/loans", `{"bookId":1,"readerId":1}`},
		{http.MethodGet, "/api/statistics", ""},
	}
	for _, r := range requests {
		status, body := send(t, h, r.method, r.path, userToken, r.body)
		if status != http.StatusForbidden || code(body) != "FORBIDDEN" {
			t.Fatalf("%s %s: 403 күтілді, алынды %d", r.method, r.path, status)
		}
	}
}

func TestBadRequests(t *testing.T) {
	h, tm := newOfflineHandler(t)
	adminToken := tokenFor(t, tm, models.RoleAdmin)

	status, body := send(t, h, http.MethodPost, "/api/auth/register", "", `{"username":"x",`)
	if status != http.StatusBadRequest || code(body) != "INVALID_JSON" {
		t.Fatalf("400 INVALID_JSON күтілді, алынды %d %s", status, code(body))
	}
	status, body = send(t, h, http.MethodPost, "/api/books", adminToken, `{"title":""}`)
	if status != http.StatusBadRequest || code(body) != "VALIDATION_ERROR" {
		t.Fatalf("400 VALIDATION_ERROR күтілді, алынды %d %s", status, code(body))
	}
	status, body = send(t, h, http.MethodGet, "/api/books/1;DROP", adminToken, "")
	if status != http.StatusBadRequest || code(body) != "INVALID_ID" {
		t.Fatalf("400 INVALID_ID күтілді, алынды %d %s", status, code(body))
	}
}

func TestRoutingErrors(t *testing.T) {
	h, _ := newOfflineHandler(t)
	if status, _ := send(t, h, http.MethodGet, "/api/unknown", "", ""); status != http.StatusNotFound {
		t.Fatalf("404 күтілді, алынды %d", status)
	}
	if status, _ := send(t, h, http.MethodPatch, "/api/books/1", "", ""); status != http.StatusMethodNotAllowed {
		t.Fatalf("405 күтілді, алынды %d", status)
	}
}
