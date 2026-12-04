package services

import (
	"math"
	"regexp"
	"strings"
	"time"

	"library-management-api/internal/models"
)

const (
	MinBookYear       = 1450
	MaxBookCopies     = 1000
	MinReaderAge      = 6
	MaxReaderAge      = 120
	MaxActiveLoans    = 5
	DefaultLoanDays   = 14
	MaxLoanDays       = 60
	TopBooksLimit     = 3
	MinPasswordLength = 8
	MaxPasswordLength = 72
)

var (
	usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_.]{3,50}$`)
	monthNames      = [12]string{
		"Қаңтар", "Ақпан", "Наурыз", "Сәуір", "Мамыр", "Маусым",
		"Шілде", "Тамыз", "Қыркүйек", "Қазан", "Қараша", "Желтоқсан",
	}
)

func normalizeBookInput(in models.BookInput) models.BookInput {
	in.Title = strings.TrimSpace(in.Title)
	in.Author = strings.TrimSpace(in.Author)
	in.Genre = strings.TrimSpace(in.Genre)
	return in
}

func validateBook(in models.BookInput) error {
	currentYear := time.Now().Year()
	switch {
	case in.Title == "":
		return badRequest("VALIDATION_ERROR", "title өрісі міндетті")
	case in.Author == "":
		return badRequest("VALIDATION_ERROR", "author өрісі міндетті")
	case in.Genre == "":
		return badRequest("VALIDATION_ERROR", "genre өрісі міндетті")
	case in.Year < MinBookYear || in.Year > currentYear:
		return badRequest("VALIDATION_ERROR", "year өрісі қате")
	case in.TotalCopies < 1 || in.TotalCopies > MaxBookCopies:
		return badRequest("VALIDATION_ERROR", "totalCopies 1-ден 1000-ға дейін болуы керек")
	}
	return nil
}

func applyBookInput(book *models.Book, in models.BookInput, activeLoans int) {
	book.Title = in.Title
	book.Author = in.Author
	book.Year = in.Year
	book.Genre = in.Genre
	book.TotalCopies = in.TotalCopies
	book.AvailableCopies = in.TotalCopies - activeLoans
}

func normalizeReaderInput(in models.ReaderInput) models.ReaderInput {
	in.FirstName = strings.TrimSpace(in.FirstName)
	in.LastName = strings.TrimSpace(in.LastName)
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	return in
}

func validateReader(in models.ReaderInput) error {
	if in.FirstName == "" {
		return badRequest("VALIDATION_ERROR", "firstName өрісі міндетті")
	}
	if in.LastName == "" {
		return badRequest("VALIDATION_ERROR", "lastName өрісі міндетті")
	}
	if !IsValidEmail(in.Email) {
		return badRequest("VALIDATION_ERROR", "email форматы қате")
	}
	if in.Age < MinReaderAge || in.Age > MaxReaderAge {
		return badRequest("VALIDATION_ERROR", "age 6-дан 120-ға дейін болуы керек")
	}
	return nil
}

func applyReaderInput(reader *models.Reader, in models.ReaderInput, defaultActive bool) {
	reader.FirstName = in.FirstName
	reader.LastName = in.LastName
	reader.Email = in.Email
	reader.Age = in.Age
	if in.IsActive != nil {
		reader.IsActive = *in.IsActive
	} else {
		reader.IsActive = defaultActive
	}
}

func IsValidEmail(email string) bool {
	if len(email) > 255 {
		return false
	}
	at := strings.Index(email, "@")
	if at < 1 || at != strings.LastIndex(email, "@") || strings.ContainsAny(email, " '\";") {
		return false
	}
	domain := email[at+1:]
	dot := strings.LastIndex(domain, ".")
	return dot > 0 && dot < len(domain)-1
}

func validateLoanInput(in models.LoanInput) (int, error) {
	if in.BookID <= 0 {
		return 0, badRequest("VALIDATION_ERROR", "bookId өрісі міндетті")
	}
	if in.ReaderID <= 0 {
		return 0, badRequest("VALIDATION_ERROR", "readerId өрісі міндетті")
	}
	if in.Days == 0 {
		return DefaultLoanDays, nil
	}
	if in.Days < 1 || in.Days > MaxLoanDays {
		return 0, badRequest("VALIDATION_ERROR", "days 1-ден 60-қа дейін болуы керек")
	}
	return in.Days, nil
}

func normalizeRegisterInput(in models.RegisterInput) models.RegisterInput {
	in.Username = strings.TrimSpace(in.Username)
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	return in
}

func validateRegister(in models.RegisterInput) error {
	if !usernamePattern.MatchString(in.Username) {
		return badRequest("VALIDATION_ERROR", "username 3-50 таңба болуы керек (әріптер, сандар, _ және .)")
	}
	if !IsValidEmail(in.Email) {
		return badRequest("VALIDATION_ERROR", "email форматы қате")
	}
	if len(in.Password) < MinPasswordLength || len(in.Password) > MaxPasswordLength {
		return badRequest("VALIDATION_ERROR", "password 8-ден 72 таңбаға дейін болуы керек")
	}
	if !hasLetterAndDigit(in.Password) {
		return badRequest("VALIDATION_ERROR", "password құрамында кемінде бір әріп және бір сан болуы керек")
	}
	return nil
}

func hasLetterAndDigit(s string) bool {
	hasLetter, hasDigit := false, false
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			hasDigit = true
		case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z'):
			hasLetter = true
		}
	}
	return hasLetter && hasDigit
}

func AvailabilityPercent(available, total int) float64 {
	if total == 0 {
		return 0
	}
	percent := float64(available) / float64(total) * 100
	return math.Round(percent*100) / 100
}

func MonthStats(months [12]int) []models.MonthStat {
	result := make([]models.MonthStat, 0, len(months))
	for i, count := range months {
		result = append(result, models.MonthStat{Month: monthNames[i], Count: count})
	}
	return result
}
