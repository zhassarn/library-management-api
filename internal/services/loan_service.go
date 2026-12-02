package services

import (
	"math"
	"sort"
	"time"

	"library-management-api/internal/models"
	"library-management-api/internal/storage"
)

const (
	MaxActiveLoans  = 5
	DefaultLoanDays = 14
	MaxLoanDays     = 60
	TopBooksLimit   = 3
)

var monthNames = [12]string{
	"Қаңтар", "Ақпан", "Наурыз", "Сәуір", "Мамыр", "Маусым",
	"Шілде", "Тамыз", "Қыркүйек", "Қазан", "Қараша", "Желтоқсан",
}

type LoanService struct {
	store *storage.MemoryStorage
	now   func() time.Time
}

func NewLoanService(store *storage.MemoryStorage) *LoanService {
	return &LoanService{store: store, now: currentTime}
}

func (s *LoanService) GetAll() []models.Loan {
	s.store.Mu.RLock()
	defer s.store.Mu.RUnlock()
	return sortedLoans(s.store.Loans)
}

func (s *LoanService) GetActive() []models.Loan {
	s.store.Mu.RLock()
	defer s.store.Mu.RUnlock()
	result := make([]models.Loan, 0)
	for _, l := range sortedLoans(s.store.Loans) {
		if !l.IsReturned {
			result = append(result, l)
		}
	}
	return result
}

func (s *LoanService) GetByID(id int) (*models.Loan, error) {
	s.store.Mu.RLock()
	defer s.store.Mu.RUnlock()
	return findLoan(s.store, id)
}

func (s *LoanService) Borrow(in models.LoanInput) (*models.Loan, error) {
	days, err := validateLoanInput(in)
	if err != nil {
		return nil, err
	}
	s.store.Mu.Lock()
	defer s.store.Mu.Unlock()

	book, err := findBook(s.store, in.BookID)
	if err != nil {
		return nil, err
	}
	reader, err := findReader(s.store, in.ReaderID)
	if err != nil {
		return nil, err
	}
	if !reader.IsActive {
		return nil, conflict("READER_NOT_ACTIVE", "Оқырман белсенді емес")
	}
	if countActiveLoansByReader(s.store, reader.ID) >= MaxActiveLoans {
		return nil, conflict("LOAN_LIMIT_EXCEEDED", "Оқырманда 5-тен артық белсенді берілім болмауы керек")
	}
	if err := decreaseCopies(book); err != nil {
		return nil, err
	}

	now := s.now()
	loan := models.Loan{
		ID:         s.store.NextLoanID(),
		BookID:     book.ID,
		ReaderID:   reader.ID,
		BorrowedAt: now,
		DueDate:    now.AddDate(0, 0, days),
	}
	s.store.Books[book.ID] = *book
	s.store.Loans[loan.ID] = loan
	return &loan, nil
}

func (s *LoanService) Return(id int) (*models.Loan, error) {
	s.store.Mu.Lock()
	defer s.store.Mu.Unlock()

	loan, err := findLoan(s.store, id)
	if err != nil {
		return nil, err
	}
	if loan.IsReturned {
		return nil, conflict("LOAN_ALREADY_RETURNED", "Кітап бұрын қайтарылған")
	}
	markReturned(loan, s.now())
	if book, err := findBook(s.store, loan.BookID); err == nil {
		increaseCopies(book)
		s.store.Books[book.ID] = *book
	}
	s.store.Loans[id] = *loan
	return loan, nil
}

func (s *LoanService) Statistics() models.Statistics {
	s.store.Mu.RLock()
	defer s.store.Mu.RUnlock()

	now := s.now()
	stats := models.Statistics{TotalBooks: len(s.store.Books), TotalReaders: len(s.store.Readers)}
	for _, b := range s.store.Books {
		stats.TotalCopies += b.TotalCopies
		stats.AvailableCopies += b.AvailableCopies
	}
	for _, r := range s.store.Readers {
		if r.IsActive {
			stats.ActiveReaders++
		}
	}
	loans := sortedLoans(s.store.Loans)
	stats.TotalLoans = len(loans)
	for _, l := range loans {
		if !l.IsReturned {
			stats.ActiveLoans++
		}
		if IsOverdue(l, now) {
			stats.OverdueLoans++
		}
	}
	stats.AvailabilityPercent = AvailabilityPercent(stats.AvailableCopies, stats.TotalCopies)
	stats.TopBooks = topBooks(loans, s.store.Books, TopBooksLimit)
	stats.LoansByMonth = monthStats(LoansPerMonth(loans, now.Year()))
	return stats
}

func findLoan(store *storage.MemoryStorage, id int) (*models.Loan, error) {
	loan, ok := store.Loans[id]
	if !ok {
		return nil, notFound("LOAN_NOT_FOUND", "Берілім табылмады")
	}
	return &loan, nil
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

func decreaseCopies(book *models.Book) error {
	if book.AvailableCopies == 0 {
		return conflict("BOOK_NOT_AVAILABLE", "Кітаптың қолжетімді даналары жоқ")
	}
	book.AvailableCopies--
	return nil
}

func increaseCopies(book *models.Book) {
	if book.AvailableCopies < book.TotalCopies {
		book.AvailableCopies++
	}
}

func markReturned(loan *models.Loan, at time.Time) {
	loan.ReturnedAt = &at
	loan.IsReturned = true
}

func IsOverdue(loan models.Loan, now time.Time) bool {
	return !loan.IsReturned && now.After(loan.DueDate)
}

func AvailabilityPercent(available, total int) float64 {
	if total == 0 {
		return 0
	}
	percent := float64(available) / float64(total) * 100
	return math.Round(percent*100) / 100
}

func LoansPerMonth(loans []models.Loan, year int) [12]int {
	var months [12]int
	for _, l := range loans {
		if l.BorrowedAt.Year() == year {
			months[int(l.BorrowedAt.Month())-1]++
		}
	}
	return months
}

func monthStats(months [12]int) []models.MonthStat {
	result := make([]models.MonthStat, 0, len(months))
	for i, count := range months {
		result = append(result, models.MonthStat{Month: monthNames[i], Count: count})
	}
	return result
}

func topBooks(loans []models.Loan, books map[int]models.Book, limit int) []models.TopBook {
	counts := make(map[int]int)
	for _, l := range loans {
		counts[l.BookID]++
	}
	result := make([]models.TopBook, 0, len(counts))
	for bookID, count := range counts {
		title := "Жойылған кітап"
		if b, ok := books[bookID]; ok {
			title = b.Title
		}
		result = append(result, models.TopBook{BookID: bookID, Title: title, LoanCount: count})
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].LoanCount == result[j].LoanCount {
			return result[i].BookID < result[j].BookID
		}
		return result[i].LoanCount > result[j].LoanCount
	})
	if len(result) > limit {
		result = result[:limit]
	}
	return result
}

func sortedLoans(m map[int]models.Loan) []models.Loan {
	loans := make([]models.Loan, 0, len(m))
	for _, l := range m {
		loans = append(loans, l)
	}
	sort.Slice(loans, func(i, j int) bool { return loans[i].ID < loans[j].ID })
	return loans
}

func currentTime() time.Time {
	return time.Now().Truncate(time.Second)
}
