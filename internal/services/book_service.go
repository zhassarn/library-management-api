package services

import (
	"context"
	"database/sql"

	"library-management-api/internal/database"
	"library-management-api/internal/models"
	"library-management-api/internal/repository"
)

var errBookNotFound = notFound("BOOK_NOT_FOUND", "Кітап табылмады")

type BookService struct {
	db    *sql.DB
	books *repository.BookRepository
	loans *repository.LoanRepository
}

func NewBookService(db *sql.DB) *BookService {
	return &BookService{
		db:    db,
		books: repository.NewBookRepository(db),
		loans: repository.NewLoanRepository(db),
	}
}

func (s *BookService) GetAll(ctx context.Context) ([]models.Book, error) {
	books, err := s.books.List(ctx)
	return books, dbError(err)
}

func (s *BookService) Search(ctx context.Context, filter models.BookFilter) ([]models.Book, error) {
	books, err := s.books.Search(ctx, filter)
	return books, dbError(err)
}

func (s *BookService) GetByID(ctx context.Context, id int) (*models.Book, error) {
	book, err := s.books.GetByID(ctx, id)
	if err != nil {
		return nil, notFoundOr(err, errBookNotFound)
	}
	return book, nil
}

func (s *BookService) Create(ctx context.Context, in models.BookInput) (*models.Book, error) {
	in = normalizeBookInput(in)
	if err := validateBook(in); err != nil {
		return nil, err
	}
	book := &models.Book{}
	applyBookInput(book, in, 0)
	if err := s.books.Create(ctx, book); err != nil {
		return nil, dbError(err)
	}
	return book, nil
}

func (s *BookService) Update(ctx context.Context, id int, in models.BookInput) (*models.Book, error) {
	in = normalizeBookInput(in)
	if err := validateBook(in); err != nil {
		return nil, err
	}
	var updated *models.Book
	err := database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		books, loans := s.books.WithTx(tx), s.loans.WithTx(tx)
		book, err := books.GetByIDForUpdate(ctx, id)
		if err != nil {
			return notFoundOr(err, errBookNotFound)
		}
		active, err := loans.CountActiveByBook(ctx, id)
		if err != nil {
			return err
		}
		if in.TotalCopies < active {
			return conflict("COPIES_LESS_THAN_ACTIVE_LOANS", "Жалпы дана саны белсенді берілімдер санынан аз болмауы керек")
		}
		applyBookInput(book, in, active)
		if err := books.Update(ctx, book); err != nil {
			return err
		}
		updated = book
		return nil
	})
	if err != nil {
		return nil, dbError(err)
	}
	return updated, nil
}

func (s *BookService) Delete(ctx context.Context, id int) error {
	err := database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		books, loans := s.books.WithTx(tx), s.loans.WithTx(tx)
		if _, err := books.GetByIDForUpdate(ctx, id); err != nil {
			return notFoundOr(err, errBookNotFound)
		}
		active, err := loans.CountActiveByBook(ctx, id)
		if err != nil {
			return err
		}
		if active > 0 {
			return conflict("BOOK_HAS_ACTIVE_LOANS", "Кітаптың белсенді берілімдері бар, оны жоюға болмайды")
		}
		return books.Delete(ctx, id)
	})
	return dbError(err)
}
