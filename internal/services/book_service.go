package services

import (
	"sort"
	"strings"
	"time"

	"library-management-api/internal/models"
	"library-management-api/internal/storage"
)

const (
	MinBookYear   = 1450
	MaxBookCopies = 1000
)

type BookService struct {
	store *storage.MemoryStorage
}

func NewBookService(store *storage.MemoryStorage) *BookService {
	return &BookService{store: store}
}

func (s *BookService) GetAll() []models.Book {
	s.store.Mu.RLock()
	defer s.store.Mu.RUnlock()
	return sortedBooks(s.store.Books)
}

func (s *BookService) GetByID(id int) (*models.Book, error) {
	s.store.Mu.RLock()
	defer s.store.Mu.RUnlock()
	return findBook(s.store, id)
}

func (s *BookService) Create(in models.BookInput) (*models.Book, error) {
	in = normalizeBookInput(in)
	if err := validateBook(in); err != nil {
		return nil, err
	}
	s.store.Mu.Lock()
	defer s.store.Mu.Unlock()
	book := models.Book{
		ID:              s.store.NextBookID(),
		Title:           in.Title,
		Author:          in.Author,
		Year:            in.Year,
		Genre:           in.Genre,
		TotalCopies:     in.TotalCopies,
		AvailableCopies: in.TotalCopies,
	}
	s.store.Books[book.ID] = book
	return &book, nil
}

func (s *BookService) Update(id int, in models.BookInput) (*models.Book, error) {
	in = normalizeBookInput(in)
	if err := validateBook(in); err != nil {
		return nil, err
	}
	s.store.Mu.Lock()
	defer s.store.Mu.Unlock()
	book, err := findBook(s.store, id)
	if err != nil {
		return nil, err
	}
	active := countActiveLoansByBook(s.store, id)
	if in.TotalCopies < active {
		return nil, conflict("COPIES_LESS_THAN_ACTIVE_LOANS", "Жалпы дана саны белсенді берілімдер санынан аз болмауы керек")
	}
	applyBookInput(book, in, active)
	s.store.Books[id] = *book
	return book, nil
}

func (s *BookService) Delete(id int) error {
	s.store.Mu.Lock()
	defer s.store.Mu.Unlock()
	if _, err := findBook(s.store, id); err != nil {
		return err
	}
	if countActiveLoansByBook(s.store, id) > 0 {
		return conflict("BOOK_HAS_ACTIVE_LOANS", "Кітаптың белсенді берілімдері бар, оны жоюға болмайды")
	}
	delete(s.store.Books, id)
	return nil
}

func (s *BookService) Search(filter models.BookFilter) []models.Book {
	s.store.Mu.RLock()
	defer s.store.Mu.RUnlock()
	return filterBooks(sortedBooks(s.store.Books), filter)
}

func findBook(store *storage.MemoryStorage, id int) (*models.Book, error) {
	book, ok := store.Books[id]
	if !ok {
		return nil, notFound("BOOK_NOT_FOUND", "Кітап табылмады")
	}
	return &book, nil
}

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

func matchesBook(book models.Book, filter models.BookFilter) bool {
	if filter.Title != "" && !containsFold(book.Title, filter.Title) {
		return false
	}
	if filter.Author != "" && !containsFold(book.Author, filter.Author) {
		return false
	}
	if filter.Genre != "" && !strings.EqualFold(book.Genre, filter.Genre) {
		return false
	}
	if filter.Year != 0 && book.Year != filter.Year {
		return false
	}
	return true
}

func filterBooks(books []models.Book, filter models.BookFilter) []models.Book {
	result := make([]models.Book, 0)
	for _, b := range books {
		if matchesBook(b, filter) {
			result = append(result, b)
		}
	}
	return result
}

func containsFold(s, substr string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(substr))
}

func sortedBooks(m map[int]models.Book) []models.Book {
	books := make([]models.Book, 0, len(m))
	for _, b := range m {
		books = append(books, b)
	}
	sort.Slice(books, func(i, j int) bool { return books[i].ID < books[j].ID })
	return books
}

func countActiveLoansByBook(store *storage.MemoryStorage, bookID int) int {
	count := 0
	for _, l := range store.Loans {
		if l.BookID == bookID && !l.IsReturned {
			count++
		}
	}
	return count
}
