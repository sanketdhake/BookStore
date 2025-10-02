package services

import (
	"context"

	"github.com/example/library-management/internal/models"
	"github.com/example/library-management/internal/repository"
)

type BookService struct {
    repo *repository.BookRepository
}

func NewBookService(r *repository.BookRepository) *BookService {
    return &BookService{repo: r}
}

func (s *BookService) AddBook(ctx context.Context, b models.Book) (models.Book, error) {
    return s.repo.Add(ctx, b)
}

func (s *BookService) ListBooks(ctx context.Context) ([]models.Book, error) {
    return s.repo.List(ctx)
}
