package services

import (
	"errors"
	"net/http"
	"testing"

	"library-management-api/internal/models"
)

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

func TestValidateBook(t *testing.T) {
	valid := models.BookInput{Title: "Go", Author: "A", Year: 2020, Genre: "IT", TotalCopies: 2}
	if err := validateBook(valid); err != nil {
		t.Fatalf("қате болмауы керек: %v", err)
	}
	cases := []models.BookInput{
		{Author: "A", Year: 2020, Genre: "IT", TotalCopies: 1},
		{Title: "Go", Author: "A", Year: 1000, Genre: "IT", TotalCopies: 1},
		{Title: "Go", Author: "A", Year: 2020, Genre: "IT", TotalCopies: 0},
	}
	for _, in := range cases {
		assertAppError(t, validateBook(in), http.StatusBadRequest, "VALIDATION_ERROR")
	}
}

func TestValidateReaderAndEmail(t *testing.T) {
	in := normalizeReaderInput(models.ReaderInput{FirstName: " Дана ", LastName: "Ә", Email: " DANA@Mail.KZ ", Age: 19})
	if err := validateReader(in); err != nil || in.Email != "dana@mail.kz" {
		t.Fatalf("валидация сәтті болуы керек: %v %s", err, in.Email)
	}
	for _, email := range []string{"", "no-at.kz", "a@b", "a@@b.kz", "' OR 1=1 --@x.kz"} {
		if IsValidEmail(email) {
			t.Fatalf("%q email жарамсыз болуы керек", email)
		}
	}
}

func TestValidateRegister(t *testing.T) {
	ok := models.RegisterInput{Username: "aruzhan", Email: "a@mail.kz", Password: "Secret123"}
	if err := validateRegister(ok); err != nil {
		t.Fatalf("қате болмауы керек: %v", err)
	}
	bad := []models.RegisterInput{
		{Username: "a", Email: "a@mail.kz", Password: "Secret123"},
		{Username: "aruzhan", Email: "bad", Password: "Secret123"},
		{Username: "aruzhan", Email: "a@mail.kz", Password: "short1"},
		{Username: "aruzhan", Email: "a@mail.kz", Password: "onlyletters"},
	}
	for _, in := range bad {
		assertAppError(t, validateRegister(in), http.StatusBadRequest, "VALIDATION_ERROR")
	}
}

func TestValidateLoanInput(t *testing.T) {
	days, err := validateLoanInput(models.LoanInput{BookID: 1, ReaderID: 1})
	if err != nil || days != DefaultLoanDays {
		t.Fatalf("әдепкі мерзім %d күтілді, алынды %d %v", DefaultLoanDays, days, err)
	}
	_, err = validateLoanInput(models.LoanInput{BookID: 1, ReaderID: 1, Days: 100})
	assertAppError(t, err, http.StatusBadRequest, "VALIDATION_ERROR")
}

func TestStatisticsHelpers(t *testing.T) {
	if got := AvailabilityPercent(3, 4); got != 75 {
		t.Fatalf("75 күтілді, алынды %v", got)
	}
	if got := AvailabilityPercent(0, 0); got != 0 {
		t.Fatalf("0 күтілді, алынды %v", got)
	}
	stats := MonthStats([12]int{2, 0, 1})
	if len(stats) != 12 || stats[0].Month != "Қаңтар" || stats[0].Count != 2 || stats[2].Count != 1 {
		t.Fatalf("айлық статистика қате: %+v", stats)
	}
}
