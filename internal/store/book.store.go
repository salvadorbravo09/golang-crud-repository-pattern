package store

import (
	"database/sql"
	"golang-crud-repository/internal/model"
)

// Define el contrato para las operaciones CRUD
type Store interface {
	GetAll() ([]*model.Libro, error)
	GetById(id int) (*model.Libro, error)
	Create(book *model.Libro) (*model.Libro, error)
	Update(id int, book *model.Libro) (*model.Libro, error)
	Delete(id int) error
}

// Implementación concreta que contiene una conexion a base de datos
type store struct {
	db *sql.DB
}

// Constructor para la implementación concreta. Funcion factory que crea una nueva instancia del store
func New(db *sql.DB) Store {
	return &store{db: db}
}

func (s *store) GetAll() ([]*model.Libro, error) {
	q := `SELECT id, titulo, autor FROM libros`
	rows, err := s.db.Query(q)
	if err != nil {
		return nil, err
	}
	// defer asegura que rows.Close() se llame al final de la función para liberar memoria
	defer rows.Close()

	// slice para guardar los resultados
	var libros []*model.Libro
	// itera sobre cada fila devuelta por la consulta
	for rows.Next() {
		// crea un puntero a un nuevo objeto Libro para cada fila
		b := &model.Libro{}
		// escanea los datos de la fila actual y los asigna a los campos del objeto Libro
		if err := rows.Scan(&b.ID, &b.Titulo, &b.Autor); err != nil {
			return nil, err
		}

		// agrega el libro a la lista de resultados
		libros = append(libros, b)
	}

	return libros, nil
}

func (s *store) GetById(id int) (*model.Libro, error) {
	q := `SELECT id, titulo, autor FROM libros WHERE id = ?`
	b := &model.Libro{}
	err := s.db.QueryRow(q, id).Scan(&b.ID, &b.Titulo, &b.Autor)
	if err != nil {
		return nil, err
	}

	return b, nil
}

func (s *store) Create(book *model.Libro) (*model.Libro, error) {
	q := `INSERT INTO libros(titulo, autor) VALUES(?, ?)`

	// exec se usa ejecutar consultas que no devuelven filas (INSERT, UPDATE, DELETE)
	resp, err := s.db.Exec(q, book.Titulo, book.Autor)
	if err != nil {
		return nil, err
	}

	// despues de insertar, obtenemos el ID auto generado de la nueva fila
	id, err := resp.LastInsertId()
	if err != nil {
		return nil, err
	}

	// asignamos el ID al objeto libro y lo retornamos
	book.ID = int(id)
	return book, nil
}

func (s *store) Update(id int, book *model.Libro) (*model.Libro, error) {
	q := `UPDATE libros SET titulo = ?, autor = ? WHERE id = ?`
	// usamos '_' para ignorar el resultado de Exec 'sql.Result' porque no lo necesitamos
	_, err := s.db.Exec(q, book.Titulo, book.Autor, id)
	if err != nil {
		return nil, err
	}
	book.ID = id
	return book, nil
}

func (s *store) Delete(id int) error {
	q := `DELETE FROM libros WHERE id = ?`
	// usamos '_' para ignorar el resultado de Exec 'sql.Result' porque no lo necesitamos
	_, err := s.db.Exec(q, id)
	if err != nil {
		return err
	}
	return nil
}
