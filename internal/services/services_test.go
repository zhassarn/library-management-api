package services

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"library-management-api/internal/models"
	"library-management-api/internal/storage"
)

func newTestStore(t *testing.T) *storage.MemoryStorage {
	t.Helper()
	store := storage.NewMemoryStorage()
	storage.Seed(store)
	return store
}

func assertAppError(t *testing.T, err error, status int, code string) {
	t.Helper()
	var appErr *AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("AppError күтілді, алынды: %v", err)
	}
	if appErr.Status != status || appErr.Code != code {
		t.Fatalf("күтілді %d %s, алынды %d %s", status, code, appErr.Status, appErr.Code)
	}
}

func TestCreateBookValidation(t *testing.T) {
	svc := NewBookService(newTestStore(t))
	_, err := svc.Create(models.BookInput{Title: "", Author: "A", Year: 2020, Genre: "IT", TotalCopies: 1})
	assertAppError(t, err, http.StatusBadRequest, "VALIDATION_ERROR")

	book, err := svc.Create(models.BookInput{Title: "Go in Action", Author: "William Kennedy", Year: 2015, Genre: "IT", TotalCopies: 2})
	if err != nil {
		t.Fatalf("қате болмауы керек: %v", err)
	}
	if book.AvailableCopies != 2 {
		t.Fatalf("AvailableCopies = %d, күтілді 2", book.AvailableCopies)
	}
}

func TestSearchBooksByAuthorAndGenre(t *testing.T) {
	svc := NewBookService(newTestStore(t))
	books := svc.Search(models.BookFilter{Author: "martin", Genre: "it"})
	if len(books) != 2 {
		t.Fatalf("2 кітап күтілді, алынды %d", len(books))
	}
}

func TestDuplicateEmail(t *testing.T) {
	svc := NewReaderService(newTestStore(t))
	_, err := svc.Create(models.ReaderInput{FirstName: "Test", LastName: "User", Email: "ASKHAT@mail.kz", Age: 22})
	assertAppError(t, err, http.StatusConflict, "EMAIL_ALREADY_EXISTS")
}

func TestBorrowAndReturnFlow(t *testing.T) {
	store := newTestStore(t)
	loans := NewLoanService(store)

	loan, err := loans.Borrow(models.LoanInput{BookID: 5, ReaderID: 2})
	if err != nil {
		t.Fatalf("беру сәтсіз: %v", err)
	}
	if store.Books[5].AvailableCopies != 0 {
		t.Fatalf("AvailableCopies 0 болуы керек")
	}

	_, err = loans.Borrow(models.LoanInput{BookID: 5, ReaderID: 1})
	assertAppError(t, err, http.StatusConflict, "BOOK_NOT_AVAILABLE")

	if _, err := loans.Return(loan.ID); err != nil {
		t.Fatalf("қайтару сәтсіз: %v", err)
	}
	if store.Books[5].AvailableCopies != 1 {
		t.Fatalf("AvailableCopies 1 болуы керек")
	}

	_, err = loans.Return(loan.ID)
	assertAppError(t, err, http.StatusConflict, "LOAN_ALREADY_RETURNED")
}

func TestBorrowRules(t *testing.T) {
	store := newTestStore(t)
	loans := NewLoanService(store)

	_, err := loans.Borrow(models.LoanInput{BookID: 1, ReaderID: 999})
	assertAppError(t, err, http.StatusNotFound, "READER_NOT_FOUND")

	_, err = loans.Borrow(models.LoanInput{BookID: 999, ReaderID: 1})
	assertAppError(t, err, http.StatusNotFound, "BOOK_NOT_FOUND")

	_, err = loans.Borrow(models.LoanInput{BookID: 1, ReaderID: 3})
	assertAppError(t, err, http.StatusConflict, "READER_NOT_ACTIVE")
}

func TestActiveLoanLimit(t *testing.T) {
	store := newTestStore(t)
	books := NewBookService(store)
	loans := NewLoanService(store)
	book, _ := books.Create(models.BookInput{Title: "Limit", Author: "Tester", Year: 2020, Genre: "IT", TotalCopies: 10})

	for i := countActiveLoansByReader(store, 1); i < MaxActiveLoans; i++ {
		if _, err := loans.Borrow(models.LoanInput{BookID: book.ID, ReaderID: 1}); err != nil {
			t.Fatalf("беру сәтсіз: %v", err)
		}
	}
	_, err := loans.Borrow(models.LoanInput{BookID: book.ID, ReaderID: 1})
	assertAppError(t, err, http.StatusConflict, "LOAN_LIMIT_EXCEEDED")
}

func TestDeleteBookWithActiveLoans(t *testing.T) {
	svc := NewBookService(newTestStore(t))
	err := svc.Delete(3)
	assertAppError(t, err, http.StatusConflict, "BOOK_HAS_ACTIVE_LOANS")
}

func TestStatisticsHelpers(t *testing.T) {
	if got := AvailabilityPercent(3, 4); got != 75 {
		t.Fatalf("75 күтілді, алынды %v", got)
	}
	now := time.Date(2026, time.March, 10, 0, 0, 0, 0, time.UTC)
	loans := []models.Loan{
		{BorrowedAt: time.Date(2026, time.January, 5, 0, 0, 0, 0, time.UTC), DueDate: now.AddDate(0, 0, -1)},
		{BorrowedAt: time.Date(2026, time.January, 9, 0, 0, 0, 0, time.UTC), DueDate: now.AddDate(0, 0, 5)},
		{BorrowedAt: time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC), DueDate: now, IsReturned: true},
	}
	months := LoansPerMonth(loans, 2026)
	if months[0] != 2 || months[2] != 1 {
		t.Fatalf("айлық статистика қате: %v", months)
	}
	if !IsOverdue(loans[0], now) || IsOverdue(loans[1], now) || IsOverdue(loans[2], now) {
		t.Fatalf("мерзімі өткен берілімдер дұрыс анықталмады")
	}
}

func TestStatistics(t *testing.T) {
	store := newTestStore(t)
	stats := NewLoanService(store).Statistics()
	if stats.TotalBooks != 5 || stats.TotalCopies != 15 || stats.AvailableCopies != 13 {
		t.Fatalf("кітап статистикасы қате: %+v", stats)
	}
	if stats.ActiveLoans != 2 || stats.OverdueLoans != 1 {
		t.Fatalf("берілім статистикасы қате: %+v", stats)
	}
	if len(stats.TopBooks) != 3 || stats.TopBooks[0].BookID != 1 {
		t.Fatalf("топ кітаптар қате: %+v", stats.TopBooks)
	}
}
