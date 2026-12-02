package storage

import (
	"sync"
	"time"

	"library-management-api/internal/models"
)

type MemoryStorage struct {
	Mu           sync.RWMutex
	Books        map[int]models.Book
	Readers      map[int]models.Reader
	Loans        map[int]models.Loan
	nextBookID   int
	nextReaderID int
	nextLoanID   int
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		Books:        make(map[int]models.Book),
		Readers:      make(map[int]models.Reader),
		Loans:        make(map[int]models.Loan),
		nextBookID:   1,
		nextReaderID: 1,
		nextLoanID:   1,
	}
}

func (s *MemoryStorage) NextBookID() int {
	id := s.nextBookID
	s.nextBookID++
	return id
}

func (s *MemoryStorage) NextReaderID() int {
	id := s.nextReaderID
	s.nextReaderID++
	return id
}

func (s *MemoryStorage) NextLoanID() int {
	id := s.nextLoanID
	s.nextLoanID++
	return id
}

func Seed(s *MemoryStorage) {
	s.Mu.Lock()
	defer s.Mu.Unlock()

	books := []models.Book{
		{Title: "Clean Code", Author: "Robert Martin", Year: 2008, Genre: "IT", TotalCopies: 3},
		{Title: "Clean Architecture", Author: "Robert Martin", Year: 2017, Genre: "IT", TotalCopies: 2},
		{Title: "The Go Programming Language", Author: "Alan Donovan", Year: 2015, Genre: "IT", TotalCopies: 4},
		{Title: "Абай жолы", Author: "Мұхтар Әуезов", Year: 1942, Genre: "Роман", TotalCopies: 5},
		{Title: "Мастер и Маргарита", Author: "Михаил Булгаков", Year: 1967, Genre: "Роман", TotalCopies: 1},
	}
	for _, b := range books {
		b.ID = s.NextBookID()
		b.AvailableCopies = b.TotalCopies
		s.Books[b.ID] = b
	}

	readers := []models.Reader{
		{FirstName: "Асхат", LastName: "Серікұлы", Email: "askhat@mail.kz", Age: 21, IsActive: true},
		{FirstName: "Айгерім", LastName: "Нұрланқызы", Email: "aigerim@mail.kz", Age: 20, IsActive: true},
		{FirstName: "Ерлан", LastName: "Қайратұлы", Email: "erlan@mail.kz", Age: 35, IsActive: false},
	}
	for _, r := range readers {
		r.ID = s.NextReaderID()
		s.Readers[r.ID] = r
	}

	now := time.Now().Truncate(time.Second)
	seedLoans := []struct {
		bookID, readerID, daysAgo, period int
		returned                          bool
	}{
		{1, 1, 70, 14, true},
		{1, 2, 40, 14, true},
		{3, 2, 20, 14, false},
		{4, 1, 5, 14, false},
	}
	for _, sl := range seedLoans {
		borrowed := now.AddDate(0, 0, -sl.daysAgo)
		loan := models.Loan{
			ID:         s.NextLoanID(),
			BookID:     sl.bookID,
			ReaderID:   sl.readerID,
			BorrowedAt: borrowed,
			DueDate:    borrowed.AddDate(0, 0, sl.period),
		}
		if sl.returned {
			returnedAt := borrowed.AddDate(0, 0, 10)
			loan.ReturnedAt = &returnedAt
			loan.IsReturned = true
		} else {
			book := s.Books[sl.bookID]
			book.AvailableCopies--
			s.Books[sl.bookID] = book
		}
		s.Loans[loan.ID] = loan
	}
}
