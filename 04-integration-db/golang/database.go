package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3" // registra o driver "sqlite3"
)

func main() {
	db, err := sql.Open("sqlite3", "./test.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("não conectou: %v", err)
	}

	sqlStmt := `
	CREATE TABLE IF NOT EXISTS users (id INTEGER PRIMARY KEY, name TEXT);
	DELETE FROM users;
	`
	if _, err := db.Exec(sqlStmt); err != nil {
		log.Fatalf("erro no schema: %v", err)
	}

	res, err := db.Exec("INSERT INTO users (name) VALUES (?)", "Gustavo")
	if err != nil {
		log.Fatal(err)
	}
	id, _ := res.LastInsertId()
	fmt.Println("usuário inserido com id:", id)
}
