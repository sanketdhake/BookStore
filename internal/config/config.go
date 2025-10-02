package config

import (
	"os"
	"time"
)

var (
    JWTSecret = []byte("supersecretkey_change_this")
    JWTExpiry = time.Hour * 2
    AdminUser = "admin"
    AdminPass = "password"
)

func GetDBConnString() string {
    dsn := os.Getenv("DATABASE_URL")
    if dsn == "" {
        dsn = "postgres://postgres:postgres@localhost:5432/librarydb?sslmode=disable"
    }
    return dsn
}
