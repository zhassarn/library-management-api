package router

import (
	"database/sql"
	"net/http"
	"strings"

	"library-management-api/internal/docs"
	"library-management-api/internal/handlers"
	"library-management-api/internal/middleware"
	"library-management-api/internal/models"
	"library-management-api/internal/response"
	"library-management-api/internal/services"
)

var knownMethods = []string{
	http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete,
}

var (
	allRoles  = []string{models.RoleUser, models.RoleAdmin}
	adminOnly = []string{models.RoleAdmin}
)

type apiRouter struct {
	mux *http.ServeMux
}

type routes struct {
	mux    *http.ServeMux
	tokens *services.TokenManager
}

func (rt routes) public(pattern string, h http.HandlerFunc) {
	rt.mux.Handle(pattern, h)
}

func (rt routes) protected(pattern string, h http.HandlerFunc, roles ...string) {
	handler := middleware.RequireRoles(roles...)(h)
	rt.mux.Handle(pattern, middleware.Authenticate(rt.tokens)(handler))
}

func New(db *sql.DB, tokens *services.TokenManager) http.Handler {
	health := handlers.NewHealthHandler(services.NewHealthService(db))
	auth := handlers.NewAuthHandler(services.NewAuthService(db, tokens))
	books := handlers.NewBookHandler(services.NewBookService(db))
	readers := handlers.NewReaderHandler(services.NewReaderService(db))
	loans := handlers.NewLoanHandler(services.NewLoanService(db))

	rt := routes{mux: http.NewServeMux(), tokens: tokens}

	rt.public("GET /api/health", health.Health)
	rt.public("GET /api/health/db", health.Database)
	rt.public("POST /api/auth/register", auth.Register)
	rt.public("POST /api/auth/login", auth.Login)
	rt.protected("GET /api/auth/me", auth.Me, allRoles...)

	rt.protected("GET /api/books", books.GetAll, allRoles...)
	rt.protected("GET /api/books/search", books.Search, allRoles...)
	rt.protected("GET /api/books/{id}", books.GetByID, allRoles...)
	rt.protected("POST /api/books", books.Create, adminOnly...)
	rt.protected("PUT /api/books/{id}", books.Update, adminOnly...)
	rt.protected("DELETE /api/books/{id}", books.Delete, adminOnly...)

	rt.protected("GET /api/readers", readers.GetAll, adminOnly...)
	rt.protected("GET /api/readers/{id}", readers.GetByID, adminOnly...)
	rt.protected("POST /api/readers", readers.Create, adminOnly...)
	rt.protected("PUT /api/readers/{id}", readers.Update, adminOnly...)
	rt.protected("DELETE /api/readers/{id}", readers.Delete, adminOnly...)
	rt.protected("GET /api/readers/{id}/loans", readers.GetLoans, adminOnly...)

	rt.protected("GET /api/loans", loans.GetAll, adminOnly...)
	rt.protected("GET /api/loans/active", loans.GetActive, adminOnly...)
	rt.protected("GET /api/loans/{id}", loans.GetByID, adminOnly...)
	rt.protected("POST /api/loans", loans.Borrow, adminOnly...)
	rt.protected("PUT /api/loans/{id}/return", loans.Return, adminOnly...)
	rt.protected("GET /api/statistics", loans.Statistics, adminOnly...)

	rt.public("GET /{$}", docs.RedirectToSwagger)
	rt.public("GET /swagger", docs.RedirectToSwagger)
	rt.public("GET /swagger/{$}", docs.SwaggerUI)
	rt.public("GET /swagger/openapi.json", docs.Spec)

	var handler http.Handler = &apiRouter{mux: rt.mux}
	handler = middleware.Recovery(handler)
	handler = middleware.Logging(handler)
	return handler
}

func (rt *apiRouter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if _, pattern := rt.mux.Handler(r); pattern != "" {
		rt.mux.ServeHTTP(w, r)
		return
	}
	allowed := rt.allowedMethods(r)
	if len(allowed) == 0 {
		response.Error(w, http.StatusNotFound, "ROUTE_NOT_FOUND", "Маршрут табылмады: "+r.URL.Path)
		return
	}
	w.Header().Set("Allow", strings.Join(allowed, ", "))
	response.Error(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", r.Method+" әдісіне рұқсат жоқ. Рұқсат етілген: "+strings.Join(allowed, ", "))
}

func (rt *apiRouter) allowedMethods(r *http.Request) []string {
	allowed := make([]string, 0, len(knownMethods))
	for _, method := range knownMethods {
		probe := r.Clone(r.Context())
		probe.Method = method
		if _, pattern := rt.mux.Handler(probe); pattern != "" {
			allowed = append(allowed, method)
		}
	}
	return allowed
}
