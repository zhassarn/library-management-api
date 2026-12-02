package router

import (
	"net/http"
	"strings"

	"library-management-api/internal/docs"
	"library-management-api/internal/handlers"
	"library-management-api/internal/middleware"
	"library-management-api/internal/response"
	"library-management-api/internal/services"
	"library-management-api/internal/storage"
)

var knownMethods = []string{
	http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete,
}

type apiRouter struct {
	mux *http.ServeMux
}

func New(store *storage.MemoryStorage) http.Handler {
	books := handlers.NewBookHandler(services.NewBookService(store))
	readers := handlers.NewReaderHandler(services.NewReaderService(store))
	loans := handlers.NewLoanHandler(services.NewLoanService(store))

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/books", books.GetAll)
	mux.HandleFunc("GET /api/books/search", books.Search)
	mux.HandleFunc("GET /api/books/{id}", books.GetByID)
	mux.HandleFunc("POST /api/books", books.Create)
	mux.HandleFunc("PUT /api/books/{id}", books.Update)
	mux.HandleFunc("DELETE /api/books/{id}", books.Delete)

	mux.HandleFunc("GET /api/readers", readers.GetAll)
	mux.HandleFunc("GET /api/readers/{id}", readers.GetByID)
	mux.HandleFunc("POST /api/readers", readers.Create)
	mux.HandleFunc("PUT /api/readers/{id}", readers.Update)
	mux.HandleFunc("DELETE /api/readers/{id}", readers.Delete)
	mux.HandleFunc("GET /api/readers/{id}/loans", readers.GetLoans)

	mux.HandleFunc("GET /api/loans", loans.GetAll)
	mux.HandleFunc("GET /api/loans/active", loans.GetActive)
	mux.HandleFunc("GET /api/loans/{id}", loans.GetByID)
	mux.HandleFunc("POST /api/loans", loans.Borrow)
	mux.HandleFunc("PUT /api/loans/{id}/return", loans.Return)
	mux.HandleFunc("GET /api/statistics", loans.Statistics)

	mux.HandleFunc("GET /{$}", docs.RedirectToSwagger)
	mux.HandleFunc("GET /swagger", docs.RedirectToSwagger)
	mux.HandleFunc("GET /swagger/{$}", docs.SwaggerUI)
	mux.HandleFunc("GET /swagger/openapi.json", docs.Spec)

	var handler http.Handler = &apiRouter{mux: mux}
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
