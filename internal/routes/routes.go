package routes

import (
	"database/sql"
	"net/http"

	"github.com/example/library-management/internal/config"
	"github.com/example/library-management/internal/controllers"
	"github.com/example/library-management/internal/middleware"
	"github.com/example/library-management/internal/repository"
	"github.com/example/library-management/internal/services"

	"github.com/gorilla/mux"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func Setup() (http.Handler, error) {
    db, err := sql.Open("pgx", config.GetDBConnString())
    if err != nil {
        return nil, err
    }

    repo := repository.NewBookRepository(db)
    service := services.NewBookService(repo)
    controller := controllers.NewBookController(service)

    r := mux.NewRouter()
    r.HandleFunc("/login", controllers.LoginHandler).Methods("POST")
    r.HandleFunc("/books", controller.ListBooksHandler).Methods("GET")
    r.Handle("/books", middleware.JWTMiddleware(http.HandlerFunc(controller.AddBookHandler))).Methods("POST")

    return r, nil
}
