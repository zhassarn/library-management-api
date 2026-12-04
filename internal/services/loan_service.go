package services

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"library-management-api/internal/database"
	"library-management-api/internal/models"
	"library-management-api/internal/repository"
)

var errLoanNotFound = notFound("LOAN_NOT_FOUND", "Берілім табылмады")

type LoanService struct {
	db      *sql.DB
	books   *repository.BookRepository
	readers *repository.ReaderRepository
	loans   *repository.LoanRepository
	now     func() time.Time
}

func NewLoanService(db *sql.DB) *LoanService {
	return &LoanService{
		db:      db,
		books:   repository.NewBookRepository(db),
		readers: repository.NewReaderRepository(db),
		loans:   repository.NewLoanRepository(db),
		now:     currentTime,
	}
}

func currentTime() time.Time {
	return time.Now().Truncate(time.Second)
}

func (s *LoanService) GetAll(ctx context.Context) ([]models.Loan, error) {
	loans, err := s.loans.List(ctx)
	return loans, dbError(err)
}

func (s *LoanService) GetActive(ctx context.Context) ([]models.Loan, error) {
	loans, err := s.loans.ListActive(ctx)
	return loans, dbError(err)
}

func (s *LoanService) GetByID(ctx context.Context, id int) (*models.Loan, error) {
	loan, err := s.loans.GetByID(ctx, id)
	if err != nil {
		return nil, notFoundOr(err, errLoanNotFound)
	}
	return loan, nil
}

func (s *LoanService) Borrow(ctx context.Context, in models.LoanInput) (*models.Loan, error) {
	days, err := validateLoanInput(in)
	if err != nil {
		return nil, err
	}

	var created *models.Loan
	err = database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		books, readers, loans := s.books.WithTx(tx), s.readers.WithTx(tx), s.loans.WithTx(tx)

		if _, err := books.GetByIDForUpdate(ctx, in.BookID); err != nil {
			return notFoundOr(err, errBookNotFound)
		}
		if _, err := books.DecreaseAvailable(ctx, in.BookID); err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return conflict("BOOK_NOT_AVAILABLE", "Кітаптың қолжетімді даналары жоқ")
			}
			return err
		}

		reader, err := readers.GetByIDForUpdate(ctx, in.ReaderID)
		if err != nil {
			return notFoundOr(err, errReaderNotFound)
		}
		if !reader.IsActive {
			return conflict("READER_NOT_ACTIVE", "Оқырман белсенді емес")
		}
		active, err := loans.CountActiveByReader(ctx, reader.ID)
		if err != nil {
			return err
		}
		if active >= MaxActiveLoans {
			return conflict("LOAN_LIMIT_EXCEEDED", "Оқырманда 5-тен артық белсенді берілім болмауы керек")
		}

		now := s.now()
		loan := &models.Loan{
			BookID:     in.BookID,
			ReaderID:   reader.ID,
			BorrowedAt: now,
			DueDate:    now.AddDate(0, 0, days),
		}
		if err := loans.Create(ctx, loan); err != nil {
			return err
		}
		created = loan
		return nil
	})
	if err != nil {
		return nil, dbError(err)
	}
	return created, nil
}

func (s *LoanService) Return(ctx context.Context, id int) (*models.Loan, error) {
	var returned *models.Loan
	err := database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		books, loans := s.books.WithTx(tx), s.loans.WithTx(tx)

		loan, err := loans.GetByIDForUpdate(ctx, id)
		if err != nil {
			return notFoundOr(err, errLoanNotFound)
		}
		if loan.IsReturned {
			return conflict("LOAN_ALREADY_RETURNED", "Кітап бұрын қайтарылған")
		}
		now := s.now()
		if err := loans.MarkReturned(ctx, id, now); err != nil {
			return err
		}
		if err := books.IncreaseAvailable(ctx, loan.BookID); err != nil {
			return err
		}
		loan.ReturnedAt = &now
		loan.IsReturned = true
		returned = loan
		return nil
	})
	if err != nil {
		return nil, dbError(err)
	}
	return returned, nil
}

func (s *LoanService) Statistics(ctx context.Context) (*models.Statistics, error) {
	now := s.now()
	bookTotals, err := s.books.Totals(ctx)
	if err != nil {
		return nil, dbError(err)
	}
	readerTotals, err := s.readers.Totals(ctx)
	if err != nil {
		return nil, dbError(err)
	}
	loanTotals, err := s.loans.Totals(ctx, now)
	if err != nil {
		return nil, dbError(err)
	}
	top, err := s.loans.TopBooks(ctx, TopBooksLimit)
	if err != nil {
		return nil, dbError(err)
	}
	months, err := s.loans.CountByMonth(ctx, now.Year())
	if err != nil {
		return nil, dbError(err)
	}

	return &models.Statistics{
		TotalBooks:          bookTotals.TotalBooks,
		TotalCopies:         bookTotals.TotalCopies,
		AvailableCopies:     bookTotals.AvailableCopies,
		AvailabilityPercent: AvailabilityPercent(bookTotals.AvailableCopies, bookTotals.TotalCopies),
		TotalReaders:        readerTotals.TotalReaders,
		ActiveReaders:       readerTotals.ActiveReaders,
		TotalLoans:          loanTotals.TotalLoans,
		ActiveLoans:         loanTotals.ActiveLoans,
		OverdueLoans:        loanTotals.OverdueLoans,
		TopBooks:            top,
		LoansByMonth:        MonthStats(months),
	}, nil
}
