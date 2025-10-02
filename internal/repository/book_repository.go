package repository

import (
	"context"
	"database/sql"

	"github.com/example/library-management/internal/models"
)

type BookRepository struct {
    db *sql.DB
}

func NewBookRepository(db *sql.DB) *BookRepository {
    return &BookRepository{db: db}
}

func (r *BookRepository) Add(ctx context.Context, b models.Book) (models.Book, error) {
    query := `INSERT INTO books (title, author, isbn, published_year)
              VALUES ($1, $2, $3, $4) RETURNING id`
    err := r.db.QueryRowContext(ctx, query, b.Title, b.Author, b.ISBN, b.PublishedYear).Scan(&b.ID)
    return b, err
}

func (r *BookRepository) List(ctx context.Context) ([]models.Book, error) {
    rows, err := r.db.QueryContext(ctx, `SELECT id, title, author, isbn, published_year FROM books`)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var books []models.Book
    for rows.Next() {
        var b models.Book
        if err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.ISBN, &b.PublishedYear); err != nil {
            return nil, err
        }
        books = append(books, b)
    }
    return books, nil
}
