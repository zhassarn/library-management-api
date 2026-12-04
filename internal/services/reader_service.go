package services

import (
	"context"
	"database/sql"

	"library-management-api/internal/database"
	"library-management-api/internal/models"
	"library-management-api/internal/repository"
)

var (
	errReaderNotFound = notFound("READER_NOT_FOUND", "Оқырман табылмады")
	errReaderEmail    = conflict("EMAIL_ALREADY_EXISTS", "Бұл email бұрын тіркелген")
)

type ReaderService struct {
	db      *sql.DB
	readers *repository.ReaderRepository
	loans   *repository.LoanRepository
}

func NewReaderService(db *sql.DB) *ReaderService {
	return &ReaderService{
		db:      db,
		readers: repository.NewReaderRepository(db),
		loans:   repository.NewLoanRepository(db),
	}
}

func (s *ReaderService) GetAll(ctx context.Context, name string) ([]models.Reader, error) {
	readers, err := s.readers.List(ctx, name)
	return readers, dbError(err)
}

func (s *ReaderService) GetByID(ctx context.Context, id int) (*models.Reader, error) {
	reader, err := s.readers.GetByID(ctx, id)
	if err != nil {
		return nil, notFoundOr(err, errReaderNotFound)
	}
	return reader, nil
}

func (s *ReaderService) Create(ctx context.Context, in models.ReaderInput) (*models.Reader, error) {
	in = normalizeReaderInput(in)
	if err := validateReader(in); err != nil {
		return nil, err
	}
	exists, err := s.readers.EmailExists(ctx, in.Email, 0)
	if err != nil {
		return nil, dbError(err)
	}
	if exists {
		return nil, errReaderEmail
	}
	reader := &models.Reader{}
	applyReaderInput(reader, in, true)
	if err := s.readers.Create(ctx, reader); err != nil {
		return nil, readerWriteError(err)
	}
	return reader, nil
}

func (s *ReaderService) Update(ctx context.Context, id int, in models.ReaderInput) (*models.Reader, error) {
	in = normalizeReaderInput(in)
	if err := validateReader(in); err != nil {
		return nil, err
	}
	var updated *models.Reader
	err := database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		readers := s.readers.WithTx(tx)
		reader, err := readers.GetByIDForUpdate(ctx, id)
		if err != nil {
			return notFoundOr(err, errReaderNotFound)
		}
		exists, err := readers.EmailExists(ctx, in.Email, id)
		if err != nil {
			return err
		}
		if exists {
			return errReaderEmail
		}
		applyReaderInput(reader, in, reader.IsActive)
		if err := readers.Update(ctx, reader); err != nil {
			return readerWriteError(err)
		}
		updated = reader
		return nil
	})
	if err != nil {
		return nil, dbError(err)
	}
	return updated, nil
}

func (s *ReaderService) Delete(ctx context.Context, id int) error {
	err := database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		readers, loans := s.readers.WithTx(tx), s.loans.WithTx(tx)
		if _, err := readers.GetByIDForUpdate(ctx, id); err != nil {
			return notFoundOr(err, errReaderNotFound)
		}
		active, err := loans.CountActiveByReader(ctx, id)
		if err != nil {
			return err
		}
		if active > 0 {
			return conflict("READER_HAS_ACTIVE_LOANS", "Оқырманның белсенді берілімдері бар, оны жоюға болмайды")
		}
		return readers.Delete(ctx, id)
	})
	return dbError(err)
}

func (s *ReaderService) GetLoans(ctx context.Context, id int) ([]models.Loan, error) {
	if _, err := s.GetByID(ctx, id); err != nil {
		return nil, err
	}
	loans, err := s.loans.ListByReader(ctx, id)
	return loans, dbError(err)
}

func readerWriteError(err error) error {
	if constraint, ok := repository.UniqueViolation(err); ok && constraint == "readers_email_key" {
		return errReaderEmail
	}
	return dbError(err)
}
