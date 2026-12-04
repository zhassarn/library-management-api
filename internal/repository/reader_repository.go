package repository

import (
	"context"
	"database/sql"

	"library-management-api/internal/database"
	"library-management-api/internal/models"
)

const readerColumns = `id, first_name, last_name, email, age, is_active`

type ReaderTotals struct {
	TotalReaders  int
	ActiveReaders int
}

type ReaderRepository struct {
	q database.DBTX
}

func NewReaderRepository(q database.DBTX) *ReaderRepository {
	return &ReaderRepository{q: q}
}

func (r *ReaderRepository) WithTx(tx *sql.Tx) *ReaderRepository {
	return &ReaderRepository{q: tx}
}

func scanReader(row interface{ Scan(...any) error }) (models.Reader, error) {
	var rd models.Reader
	err := row.Scan(&rd.ID, &rd.FirstName, &rd.LastName, &rd.Email, &rd.Age, &rd.IsActive)
	return rd, err
}

func (r *ReaderRepository) List(ctx context.Context, name string) ([]models.Reader, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	rows, err := r.q.QueryContext(ctx, `SELECT `+readerColumns+` FROM readers
		WHERE $1 = '' OR (first_name || ' ' || last_name) ILIKE '%' || $1 || '%'
		ORDER BY id`, escapeLike(name))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	readers := make([]models.Reader, 0)
	for rows.Next() {
		rd, err := scanReader(rows)
		if err != nil {
			return nil, err
		}
		readers = append(readers, rd)
	}
	return readers, rows.Err()
}

func (r *ReaderRepository) GetByID(ctx context.Context, id int) (*models.Reader, error) {
	return r.getOne(ctx, `SELECT `+readerColumns+` FROM readers WHERE id = $1`, id)
}

func (r *ReaderRepository) GetByIDForUpdate(ctx context.Context, id int) (*models.Reader, error) {
	return r.getOne(ctx, `SELECT `+readerColumns+` FROM readers WHERE id = $1 FOR UPDATE`, id)
}

func (r *ReaderRepository) getOne(ctx context.Context, query string, id int) (*models.Reader, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	rd, err := scanReader(r.q.QueryRowContext(ctx, query, id))
	if err != nil {
		return nil, notFound(err)
	}
	return &rd, nil
}

func (r *ReaderRepository) EmailExists(ctx context.Context, email string, exceptID int) (bool, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	var exists bool
	err := r.q.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM readers WHERE lower(email) = lower($1) AND id <> $2)`,
		email, exceptID).Scan(&exists)
	return exists, err
}

func (r *ReaderRepository) Create(ctx context.Context, rd *models.Reader) error {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	return r.q.QueryRowContext(ctx, `INSERT INTO readers (first_name, last_name, email, age, is_active)
		VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		rd.FirstName, rd.LastName, rd.Email, rd.Age, rd.IsActive,
	).Scan(&rd.ID)
}

func (r *ReaderRepository) Update(ctx context.Context, rd *models.Reader) error {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	res, err := r.q.ExecContext(ctx, `UPDATE readers
		SET first_name = $1, last_name = $2, email = $3, age = $4, is_active = $5
		WHERE id = $6`,
		rd.FirstName, rd.LastName, rd.Email, rd.Age, rd.IsActive, rd.ID)
	return affected(res, err)
}

func (r *ReaderRepository) Delete(ctx context.Context, id int) error {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	res, err := r.q.ExecContext(ctx, `DELETE FROM readers WHERE id = $1`, id)
	return affected(res, err)
}

func (r *ReaderRepository) Totals(ctx context.Context) (ReaderTotals, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	var t ReaderTotals
	err := r.q.QueryRowContext(ctx, `SELECT count(*), count(*) FILTER (WHERE is_active) FROM readers`).
		Scan(&t.TotalReaders, &t.ActiveReaders)
	return t, err
}
