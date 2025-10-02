package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/example/library-management/internal/routes"
)

func main() {
    r, err := routes.Setup()
    if err != nil {
        log.Fatal("Failed to setup routes: ", err)
    }

    addr := ":8080"
    fmt.Printf("Server starting at %s\n", addr)
    log.Fatal(http.ListenAndServe(addr, r))
}
