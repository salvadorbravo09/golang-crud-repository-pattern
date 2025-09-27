package main

import (
	"database/sql"
	"fmt"
	"golang-crud-repository/internal/service"
	"golang-crud-repository/internal/store"
	"golang-crud-repository/internal/transport"
	"log"
	"net/http"

	_ "modernc.org/sqlite"
)

func main() {
	// Conexion a la base de datos (SQLite)
	db, err := sql.Open("sqlite", "./books.db")
	if err != nil {
		log.Fatalf("Error al conectar a la base de datos: %v", err)
	}
	defer db.Close()

	// Crear la tabla si no existe
	q := `
			CREATE TABLE IF NOT EXISTS libros (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				titulo TEXT NOT NULL,
				autor TEXT NOT NULL
			);
	`
	if _, err := db.Exec(q); err != nil {
		log.Fatalf("Error al crear la tabla: %v", err)
	}

	// Inyectar nuestra dependencia
	bookStore := store.New(db)
	bookService := service.New(bookStore)
	bookHandler := transport.New(bookService)

	// Registro de rutas y handlers
	// El servidor HTTP de Go ejecutara cada handler en una gorutine separada
	http.HandleFunc("/books", bookHandler.HandleBooks)
	http.HandleFunc("/books/", bookHandler.HandleBookByID)

	fmt.Println("Servidor ejecutandose en http://localhost:8000")

	// Empezar y escuchar al servidor
	log.Fatal(http.ListenAndServe(":8000", nil))
}
