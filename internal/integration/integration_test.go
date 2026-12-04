package integration

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"library-management-api/internal/database"
	"library-management-api/internal/models"
	"library-management-api/internal/router"
	"library-management-api/internal/services"
)

const testSecret = "integration-secret-key-at-least-32-chars"

func setupDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL орнатылмаған – PostgreSQL интеграциялық тесті өткізілді")
	}
	db, err := database.OpenDSN(dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := database.WaitForConnection(db); err != nil {
		t.Fatalf("тест дерекқорына қосылу мүмкін емес: %v", err)
	}
	ctx := context.Background()
	if _, err := db.ExecContext(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public;`); err != nil {
		t.Fatalf("схеманы тазалау қатесі: %v", err)
	}
	if err := database.Migrate(db, "../../migrations"); err != nil {
		t.Fatalf("миграция қатесі: %v", err)
	}
	return db
}

func appCode(err error) string {
	var appErr *services.AppError
	if errors.As(err, &appErr) {
		return appErr.Code
	}
	return ""
}

func availableCopies(t *testing.T, db *sql.DB, bookID int) int {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT available_copies FROM books WHERE id = $1`, bookID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func countRows(t *testing.T, db *sql.DB, table string) int {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM ` + table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestBookCRUDPersistsInPostgres(t *testing.T) {
	db := setupDB(t)
	ctx := context.Background()

	created, err := services.NewBookService(db).Create(ctx, models.BookInput{
		Title: "Learning Go", Author: "Jon Bodner", Year: 2021, Genre: "IT", TotalCopies: 2,
	})
	if err != nil {
		t.Fatal(err)
	}

	fresh := services.NewBookService(db)
	got, err := fresh.GetByID(ctx, created.ID)
	if err != nil || got.Title != "Learning Go" || got.AvailableCopies != 2 {
		t.Fatalf("кітап PostgreSQL-ден оқылмады: %+v %v", got, err)
	}

	updated, err := fresh.Update(ctx, created.ID, models.BookInput{
		Title: "Learning Go 2", Author: "Jon Bodner", Year: 2024, Genre: "IT", TotalCopies: 5,
	})
	if err != nil || updated.TotalCopies != 5 || updated.AvailableCopies != 5 {
		t.Fatalf("жаңарту қатесі: %+v %v", updated, err)
	}

	if err := fresh.Delete(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := fresh.GetByID(ctx, created.ID); appCode(err) != "BOOK_NOT_FOUND" {
		t.Fatalf("жойылған кітап табылмауы керек: %v", err)
	}
}

func TestUniqueConstraints(t *testing.T) {
	db := setupDB(t)
	ctx := context.Background()

	_, err := services.NewReaderService(db).Create(ctx, models.ReaderInput{
		FirstName: "Test", LastName: "User", Email: "ASKHAT@mail.kz", Age: 22,
	})
	if appCode(err) != "EMAIL_ALREADY_EXISTS" {
		t.Fatalf("EMAIL_ALREADY_EXISTS күтілді: %v", err)
	}

	auth := services.NewAuthService(db, services.NewTokenManager(testSecret, time.Hour))
	in := models.RegisterInput{Username: "aruzhan", Email: "aruzhan@mail.kz", Password: "Secret123"}
	if _, err := auth.Register(ctx, in); err != nil {
		t.Fatal(err)
	}
	in.Username = "aruzhan2"
	if _, err := auth.Register(ctx, in); appCode(err) != "EMAIL_ALREADY_EXISTS" {
		t.Fatalf("EMAIL_ALREADY_EXISTS күтілді: %v", err)
	}

	var hash string
	if err := db.QueryRow(`SELECT password_hash FROM users WHERE username = 'aruzhan'`).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if hash == "Secret123" || !strings.HasPrefix(hash, "$2a$") {
		t.Fatalf("құпиясөз хештелмеген: %s", hash)
	}
}

func TestBorrowTransactionCommitAndRollback(t *testing.T) {
	db := setupDB(t)
	ctx := context.Background()
	loans := services.NewLoanService(db)

	before := availableCopies(t, db, 1)
	loansBefore := countRows(t, db, "loans")

	loan, err := loans.Borrow(ctx, models.LoanInput{BookID: 1, ReaderID: 1})
	if err != nil {
		t.Fatalf("беру сәтсіз: %v", err)
	}
	if availableCopies(t, db, 1) != before-1 || countRows(t, db, "loans") != loansBefore+1 {
		t.Fatalf("COMMIT кейін дана саны 1-ге азаюы және жазба қосылуы керек")
	}

	_, err = loans.Borrow(ctx, models.LoanInput{BookID: 1, ReaderID: 3})
	if appCode(err) != "READER_NOT_ACTIVE" {
		t.Fatalf("READER_NOT_ACTIVE күтілді: %v", err)
	}
	if availableCopies(t, db, 1) != before-1 || countRows(t, db, "loans") != loansBefore+1 {
		t.Fatalf("ROLLBACK кейін деректер өзгермеуі керек")
	}

	if _, err := loans.Return(ctx, loan.ID); err != nil {
		t.Fatal(err)
	}
	if availableCopies(t, db, 1) != before {
		t.Fatalf("қайтарғаннан кейін дана саны қалпына келуі керек")
	}
	if _, err := loans.Return(ctx, loan.ID); appCode(err) != "LOAN_ALREADY_RETURNED" {
		t.Fatalf("LOAN_ALREADY_RETURNED күтілді: %v", err)
	}
}

func TestConcurrentBorrowLastCopy(t *testing.T) {
	db := setupDB(t)
	loans := services.NewLoanService(db)

	const workers = 10
	var wg sync.WaitGroup
	var mu sync.Mutex
	success, notAvailable := 0, 0
	start := make(chan struct{})
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			_, err := loans.Borrow(context.Background(), models.LoanInput{BookID: 5, ReaderID: 1 + i%2})
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				success++
			case appCode(err) == "BOOK_NOT_AVAILABLE":
				notAvailable++
			default:
				t.Errorf("күтпеген қате: %v", err)
			}
		}(i)
	}
	close(start)
	wg.Wait()

	if success != 1 || notAvailable != workers-1 {
		t.Fatalf("тек 1 беру сәтті болуы керек: success=%d, notAvailable=%d", success, notAvailable)
	}
	if availableCopies(t, db, 5) != 0 {
		t.Fatalf("available_copies 0 болуы керек")
	}
}

func TestActiveLoanLimitAndDeleteRules(t *testing.T) {
	db := setupDB(t)
	ctx := context.Background()
	books := services.NewBookService(db)
	loans := services.NewLoanService(db)

	book, err := books.Create(ctx, models.BookInput{Title: "Limit", Author: "T", Year: 2020, Genre: "IT", TotalCopies: 10})
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i < services.MaxActiveLoans; i++ {
		if _, err := loans.Borrow(ctx, models.LoanInput{BookID: book.ID, ReaderID: 1}); err != nil {
			t.Fatalf("беру сәтсіз: %v", err)
		}
	}
	before := availableCopies(t, db, book.ID)
	if _, err := loans.Borrow(ctx, models.LoanInput{BookID: book.ID, ReaderID: 1}); appCode(err) != "LOAN_LIMIT_EXCEEDED" {
		t.Fatalf("LOAN_LIMIT_EXCEEDED күтілді: %v", err)
	}
	if availableCopies(t, db, book.ID) != before {
		t.Fatalf("шектеу қатесінен кейін ROLLBACK болуы керек")
	}

	if err := books.Delete(ctx, book.ID); appCode(err) != "BOOK_HAS_ACTIVE_LOANS" {
		t.Fatalf("BOOK_HAS_ACTIVE_LOANS күтілді: %v", err)
	}
	if err := services.NewReaderService(db).Delete(ctx, 1); appCode(err) != "READER_HAS_ACTIVE_LOANS" {
		t.Fatalf("READER_HAS_ACTIVE_LOANS күтілді: %v", err)
	}
}

func TestSQLInjectionIsHarmless(t *testing.T) {
	db := setupDB(t)
	ctx := context.Background()
	books := services.NewBookService(db)
	before := countRows(t, db, "books")

	for _, payload := range []string{"' OR '1'='1", "'; DROP TABLE books; --", "%", "_"} {
		result, err := books.Search(ctx, models.BookFilter{Title: payload, Author: payload})
		if err != nil {
			t.Fatalf("іздеу қатесі: %v", err)
		}
		if len(result) != 0 {
			t.Fatalf("%q инъекциясы нәтиже қайтармауы керек, алынды %d", payload, len(result))
		}
	}
	auth := services.NewAuthService(db, services.NewTokenManager(testSecret, time.Hour))
	if _, err := auth.Login(ctx, models.LoginInput{Email: "' OR 1=1 --", Password: "x"}); appCode(err) != "INVALID_CREDENTIALS" {
		t.Fatalf("INVALID_CREDENTIALS күтілді: %v", err)
	}
	if countRows(t, db, "books") != before {
		t.Fatalf("books кестесі өзгермеуі керек")
	}
}

func TestStatisticsFromPostgres(t *testing.T) {
	db := setupDB(t)
	stats, err := services.NewLoanService(db).Statistics(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if stats.TotalBooks != 5 || stats.TotalCopies != 15 || stats.AvailableCopies != 13 {
		t.Fatalf("кітап статистикасы қате: %+v", stats)
	}
	if stats.TotalReaders != 3 || stats.ActiveReaders != 2 || stats.ActiveLoans != 2 || stats.OverdueLoans != 1 {
		t.Fatalf("статистика қате: %+v", stats)
	}
	if len(stats.TopBooks) != 3 || stats.TopBooks[0].Title != "Clean Code" || stats.TopBooks[0].LoanCount != 2 {
		t.Fatalf("топ кітаптар қате: %+v", stats.TopBooks)
	}
}

func TestHTTPAuthFlow(t *testing.T) {
	db := setupDB(t)
	h := router.New(db, services.NewTokenManager(testSecret, time.Hour))

	do := func(method, path, token, body string) (int, map[string]any) {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		var parsed map[string]any
		json.Unmarshal(rec.Body.Bytes(), &parsed)
		return rec.Code, parsed
	}
	login := func(email, password string) string {
		status, body := do(http.MethodPost, "/api/auth/login", "", `{"email":"`+email+`","password":"`+password+`"}`)
		if status != http.StatusOK {
			t.Fatalf("login 200 күтілді, алынды %d", status)
		}
		return body["result"].(map[string]any)["token"].(string)
	}

	if status, _ := do(http.MethodPost, "/api/auth/register", "", `{"username":"aruzhan","email":"aruzhan@mail.kz","password":"Secret123"}`); status != http.StatusCreated {
		t.Fatalf("register 201 күтілді, алынды %d", status)
	}
	if status, _ := do(http.MethodPost, "/api/auth/login", "", `{"email":"aruzhan@mail.kz","password":"Wrong123"}`); status != http.StatusUnauthorized {
		t.Fatalf("қате құпиясөз 401 күтілді, алынды %d", status)
	}

	userToken := login("aruzhan@mail.kz", "Secret123")
	if status, body := do(http.MethodGet, "/api/auth/me", userToken, ""); status != http.StatusOK || body["result"].(map[string]any)["role"] != "USER" {
		t.Fatalf("me 200 USER күтілді, алынды %d", status)
	}
	if status, _ := do(http.MethodGet, "/api/books", userToken, ""); status != http.StatusOK {
		t.Fatalf("USER кітаптарды көре алуы керек, алынды %d", status)
	}
	newBook := `{"title":"Learning Go","author":"Jon Bodner","year":2021,"genre":"IT","totalCopies":2}`
	if status, _ := do(http.MethodPost, "/api/books", userToken, newBook); status != http.StatusForbidden {
		t.Fatalf("USER үшін 403 күтілді, алынды %d", status)
	}

	adminToken := login("admin@library.kz", "Admin123!")
	if status, _ := do(http.MethodPost, "/api/books", adminToken, newBook); status != http.StatusCreated {
		t.Fatalf("ADMIN үшін 201 күтілді, алынды %d", status)
	}
	if status, _ := do(http.MethodGet, "/api/health/db", "", ""); status != http.StatusOK {
		t.Fatalf("health/db 200 күтілді, алынды %d", status)
	}
}
