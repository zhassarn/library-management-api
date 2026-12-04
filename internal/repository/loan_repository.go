package repository

import (
	"context"
	"database/sql"
	"time"

	"library-management-api/internal/database"
	"library-management-api/internal/models"
)

const loanColumns = `id, book_id, reader_id, borrowed_at, due_date, returned_at, is_returned`

type LoanTotals struct {
	TotalLoans   int
	ActiveLoans  int
	OverdueLoans int
}

type LoanRepository struct {
	q database.DBTX
}

func NewLoanRepository(q database.DBTX) *LoanRepository {
	return &LoanRepository{q: q}
}

func (r *LoanRepository) WithTx(tx *sql.Tx) *LoanRepository {
	return &LoanRepository{q: tx}
}

func scanLoan(row interface{ Scan(...any) error }) (models.Loan, error) {
	var l models.Loan
	err := row.Scan(&l.ID, &l.BookID, &l.ReaderID, &l.BorrowedAt, &l.DueDate, &l.ReturnedAt, &l.IsReturned)
	return l, err
}

func (r *LoanRepository) queryLoans(ctx context.Context, query string, args ...any) ([]models.Loan, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	rows, err := r.q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	loans := make([]models.Loan, 0)
	for rows.Next() {
		l, err := scanLoan(rows)
		if err != nil {
			return nil, err
		}
		loans = append(loans, l)
	}
	return loans, rows.Err()
}

func (r *LoanRepository) List(ctx context.Context) ([]models.Loan, error) {
	return r.queryLoans(ctx, `SELECT `+loanColumns+` FROM loans ORDER BY id`)
}

func (r *LoanRepository) ListActive(ctx context.Context) ([]models.Loan, error) {
	return r.queryLoans(ctx, `SELECT `+loanColumns+` FROM loans WHERE is_returned = FALSE ORDER BY id`)
}

func (r *LoanRepository) ListByReader(ctx context.Context, readerID int) ([]models.Loan, error) {
	return r.queryLoans(ctx, `SELECT `+loanColumns+` FROM loans WHERE reader_id = $1 ORDER BY id`, readerID)
}

func (r *LoanRepository) GetByID(ctx context.Context, id int) (*models.Loan, error) {
	return r.getOne(ctx, `SELECT `+loanColumns+` FROM loans WHERE id = $1`, id)
}

func (r *LoanRepository) GetByIDForUpdate(ctx context.Context, id int) (*models.Loan, error) {
	return r.getOne(ctx, `SELECT `+loanColumns+` FROM loans WHERE id = $1 FOR UPDATE`, id)
}

func (r *LoanRepository) getOne(ctx context.Context, query string, id int) (*models.Loan, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	l, err := scanLoan(r.q.QueryRowContext(ctx, query, id))
	if err != nil {
		return nil, notFound(err)
	}
	return &l, nil
}

func (r *LoanRepository) Create(ctx context.Context, l *models.Loan) error {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	return r.q.QueryRowContext(ctx, `INSERT INTO loans (book_id, reader_id, borrowed_at, due_date, is_returned)
		VALUES ($1, $2, $3, $4, FALSE) RETURNING id`,
		l.BookID, l.ReaderID, l.BorrowedAt, l.DueDate,
	).Scan(&l.ID)
}

func (r *LoanRepository) MarkReturned(ctx context.Context, id int, at time.Time) error {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	res, err := r.q.ExecContext(ctx, `UPDATE loans SET returned_at = $1, is_returned = TRUE
		WHERE id = $2 AND is_returned = FALSE`, at, id)
	return affected(res, err)
}

func (r *LoanRepository) CountActiveByBook(ctx context.Context, bookID int) (int, error) {
	return r.count(ctx, `SELECT count(*) FROM loans WHERE book_id = $1 AND is_returned = FALSE`, bookID)
}

func (r *LoanRepository) CountActiveByReader(ctx context.Context, readerID int) (int, error) {
	return r.count(ctx, `SELECT count(*) FROM loans WHERE reader_id = $1 AND is_returned = FALSE`, readerID)
}

func (r *LoanRepository) count(ctx context.Context, query string, id int) (int, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	var n int
	err := r.q.QueryRowContext(ctx, query, id).Scan(&n)
	return n, err
}

func (r *LoanRepository) Totals(ctx context.Context, now time.Time) (LoanTotals, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	var t LoanTotals
	err := r.q.QueryRowContext(ctx, `SELECT count(*),
			count(*) FILTER (WHERE is_returned = FALSE),
			count(*) FILTER (WHERE is_returned = FALSE AND due_date < $1)
		FROM loans`, now).Scan(&t.TotalLoans, &t.ActiveLoans, &t.OverdueLoans)
	return t, err
}

func (r *LoanRepository) TopBooks(ctx context.Context, limit int) ([]models.TopBook, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	rows, err := r.q.QueryContext(ctx, `SELECT b.id, b.title, count(l.id) AS loan_count
		FROM loans l JOIN books b ON b.id = l.book_id
		GROUP BY b.id, b.title
		ORDER BY loan_count DESC, b.id
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	top := make([]models.TopBook, 0, limit)
	for rows.Next() {
		var t models.TopBook
		if err := rows.Scan(&t.BookID, &t.Title, &t.LoanCount); err != nil {
			return nil, err
		}
		top = append(top, t)
	}
	return top, rows.Err()
}

func (r *LoanRepository) CountByMonth(ctx context.Context, year int) ([12]int, error) {
	var months [12]int
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	rows, err := r.q.QueryContext(ctx, `SELECT EXTRACT(MONTH FROM borrowed_at)::int AS month, count(*)
		FROM loans
		WHERE EXTRACT(YEAR FROM borrowed_at)::int = $1
		GROUP BY month`, year)
	if err != nil {
		return months, err
	}
	defer rows.Close()

	for rows.Next() {
		var month, count int
		if err := rows.Scan(&month, &count); err != nil {
			return months, err
		}
		if month >= 1 && month <= 12 {
			months[month-1] = count
		}
	}
	return months, rows.Err()
}
