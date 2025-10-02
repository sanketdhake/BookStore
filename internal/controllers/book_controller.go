package controllers

import (
	"encoding/json"
	"net/http"

	"github.com/example/library-management/internal/models"
	"github.com/example/library-management/internal/services"
)

type BookController struct {
    Service *services.BookService
}

func NewBookController(s *services.BookService) *BookController {
    return &BookController{Service: s}
}

func (c *BookController) AddBookHandler(w http.ResponseWriter, r *http.Request) {
    var req models.Book
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "invalid request body", http.StatusBadRequest)
        return
    }
    if req.Title == "" || req.Author == "" {
        http.Error(w, "title and author required", http.StatusBadRequest)
        return
    }
    created, err := c.Service.AddBook(r.Context(), req)
    if err != nil {
        http.Error(w, "could not create book", http.StatusInternalServerError)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(created)
}

func (c *BookController) ListBooksHandler(w http.ResponseWriter, r *http.Request) {
    books, err := c.Service.ListBooks(r.Context())
    if err != nil {
        http.Error(w, "could not list books", http.StatusInternalServerError)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(books)
}
