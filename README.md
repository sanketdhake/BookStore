Create a Go project using 
go mod init github.com/example/library-management

install dependencies
go get github.com/golang-jwt/jwt/v5
go get github.com/gorilla/mux
go get github.com/jackc/pgx/v5
go get github.com/jackc/pgx/v5/stdlib


create postgresql tables
CREATE DATABASE librarydb;

\c librarydb

CREATE TABLE books (
    id SERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    author TEXT NOT NULL,
    isbn TEXT,
    published_year INT
);


run app using 
go run ./cmd/server

trigger below curls to get results
curl -X POST http://localhost:8080/login -H "Content-Type: application/json" -d "{\"username\":\"admin\",\"password\":\"password\"}"

curl -X POST http://localhost:8080/books -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3NTk0MjY5MzksImlhdCI6MTc1OTQxOTczOSwic3ViIjoiYWRtaW4ifQ.qrofwoDQPKYF9djLXDx_XzhQ1hWmyYgvDvdBH_7cLAI" -H "Content-Type: application/json" -d "{\"title\":\"Go in Action\",\"author\":\"William Kennedy\",\"isbn\":\"9781617291784\",\"published_year\":2015}"

curl http://localhost:8080/books



