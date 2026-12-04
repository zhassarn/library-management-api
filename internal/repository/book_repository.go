package repository

import (
	"context"
	"database/sql"

	"library-management-api/internal/database"
	"library-management-api/internal/models"
)

const bookColumns = `id, title, author, year, genre, total_copies, available_copies`

type BookTotals struct {
	TotalBooks      int
	TotalCopies     int
	AvailableCopies int
}

type BookRepository struct {
	q database.DBTX
}

func NewBookRepository(q database.DBTX) *BookRepository {
	return &BookRepository{q: q}
}

func (r *BookRepository) WithTx(tx *sql.Tx) *BookRepository {
	return &BookRepository{q: tx}
}

func scanBook(row interface{ Scan(...any) error }) (models.Book, error) {
	var b models.Book
	err := row.Scan(&b.ID, &b.Title, &b.Author, &b.Year, &b.Genre, &b.TotalCopies, &b.AvailableCopies)
	return b, err
}

func (r *BookRepository) queryBooks(ctx context.Context, query string, args ...any) ([]models.Book, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	rows, err := r.q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	books := make([]models.Book, 0)
	for rows.Next() {
		b, err := scanBook(rows)
		if err != nil {
			return nil, err
		}
		books = append(books, b)
	}
	return books, rows.Err()
}

func (r *BookRepository) List(ctx context.Context) ([]models.Book, error) {
	return r.queryBooks(ctx, `SELECT `+bookColumns+` FROM books ORDER BY id`)
}

func (r *BookRepository) Search(ctx context.Context, f models.BookFilter) ([]models.Book, error) {
	return r.queryBooks(ctx, `SELECT `+bookColumns+` FROM books
		WHERE ($1 = '' OR title ILIKE '%' || $1 || '%')
		  AND ($2 = '' OR author ILIKE '%' || $2 || '%')
		  AND ($3 = '' OR lower(genre) = lower($3))
		  AND ($4 = 0 OR year = $4)
		ORDER BY id`,
		escapeLike(f.Title), escapeLike(f.Author), f.Genre, f.Year)
}

func (r *BookRepository) GetByID(ctx context.Context, id int) (*models.Book, error) {
	return r.getOne(ctx, `SELECT `+bookColumns+` FROM books WHERE id = $1`, id)
}

func (r *BookRepository) GetByIDForUpdate(ctx context.Context, id int) (*models.Book, error) {
	return r.getOne(ctx, `SELECT `+bookColumns+` FROM books WHERE id = $1 FOR UPDATE`, id)
}

func (r *BookRepository) getOne(ctx context.Context, query string, id int) (*models.Book, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	b, err := scanBook(r.q.QueryRowContext(ctx, query, id))
	if err != nil {
		return nil, notFound(err)
	}
	return &b, nil
}

func (r *BookRepository) Create(ctx context.Context, b *models.Book) error {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	return r.q.QueryRowContext(ctx, `INSERT INTO books (title, author, year, genre, total_copies, available_copies)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		b.Title, b.Author, b.Year, b.Genre, b.TotalCopies, b.AvailableCopies,
	).Scan(&b.ID)
}

func (r *BookRepository) Update(ctx context.Context, b *models.Book) error {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	res, err := r.q.ExecContext(ctx, `UPDATE books
		SET title = $1, author = $2, year = $3, genre = $4, total_copies = $5, available_copies = $6
		WHERE id = $7`,
		b.Title, b.Author, b.Year, b.Genre, b.TotalCopies, b.AvailableCopies, b.ID)
	return affected(res, err)
}

func (r *BookRepository) Delete(ctx context.Context, id int) error {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	res, err := r.q.ExecContext(ctx, `DELETE FROM books WHERE id = $1`, id)
	return affected(res, err)
}

func (r *BookRepository) DecreaseAvailable(ctx context.Context, id int) (int, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	var available int
	err := r.q.QueryRowContext(ctx, `UPDATE books SET available_copies = available_copies - 1
		WHERE id = $1 AND available_copies > 0 RETURNING available_copies`, id).Scan(&available)
	return available, notFound(err)
}

func (r *BookRepository) IncreaseAvailable(ctx context.Context, id int) error {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	_, err := r.q.ExecContext(ctx, `UPDATE books SET available_copies = available_copies + 1
		WHERE id = $1 AND available_copies < total_copies`, id)
	return err
}

func (r *BookRepository) Totals(ctx context.Context) (BookTotals, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	var t BookTotals
	err := r.q.QueryRowContext(ctx, `SELECT count(*), COALESCE(sum(total_copies), 0), COALESCE(sum(available_copies), 0)
		FROM books`).Scan(&t.TotalBooks, &t.TotalCopies, &t.AvailableCopies)
	return t, err
}

func affected(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
