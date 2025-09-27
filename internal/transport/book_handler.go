package transport

import (
	"encoding/json"
	"golang-crud-repository/internal/model"
	"golang-crud-repository/internal/service"
	"net/http"
	"strconv"
	"strings"
)

type BookHandler struct {
	service *service.Service
}

func New(s *service.Service) *BookHandler {
	return &BookHandler{service: s}
}

func (h *BookHandler) HandleBooks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		// llama al servicio para obtener todos los libros
		libros, err := h.service.GetAllBooks()
		if err != nil {
			// si hay un error, envia una respuesta de error
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// establece el tipo de contenido de la respuesta a JSON
		w.Header().Set("Content-Type", "application/json")
		// codifica la lista de libros como JSON y la escribe en la respuesta
		json.NewEncoder(w).Encode(libros)

	case http.MethodPost:
		// crea una variable 'libro' vacia para almacenar los datos de la peticion
		var libro model.Libro
		if err := json.NewDecoder(r.Body).Decode(&libro); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		// llama al servicio para crear un nuevo libro
		created, err := h.service.CreateBook(&libro)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// establece el codigo de estado de la respuesta a 201
		w.WriteHeader(http.StatusCreated)
		w.Header().Set("Content-Type", "application/json")

		// codifica el libro recien creado (que ahora tiene un ID) y lo envia como respuesta
		json.NewEncoder(w).Encode(created)

	default:
		http.Error(w, "Metodo no permitido", http.StatusMethodNotAllowed)
	}
}

func (h *BookHandler) HandleBookByID(w http.ResponseWriter, r *http.Request) {
	// extrae el ID de la URL. Por ejemplo, si la URL es "/books/123", extrae "123"
	idStr := strings.TrimPrefix(r.URL.Path, "/books/")
	id, err := strconv.Atoi(idStr) // convierte el ID de string a int

	if err != nil {
		http.Error(w, "ID invalido", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		libro, err := h.service.GetBookById(id)
		if err != nil {
			http.Error(w, "Libro no encontrado", http.StatusNotFound)
			return
		}

		// si se encuentra el libro, se establece el header y se codifica el objeto libro a JSON en la respuesta
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(libro)

	case http.MethodPut:
		var libro model.Libro
		if err := json.NewDecoder(r.Body).Decode(&libro); err != nil {
			http.Error(w, "Datos invalidos", http.StatusBadRequest)
			return
		}

		// llama al servicio para actualizar el libro, pasandole el ID de la URL y los nuevos datos del cuerpo de la peticion
		updated, err := h.service.UpdateBook(id, &libro)
		if err != nil {
			http.Error(w, "Error al actualizar el libro", http.StatusInternalServerError)
			return
		}

		// devuelve el libro actualizado en formato JSON
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(updated)

	case http.MethodDelete:
		err := h.service.DeleteBook(id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// si la eliminacion es exitosa, se envia un codigo de estado 204 (No Content)
		w.WriteHeader(http.StatusNoContent)

	default:
		http.Error(w, "Metodo no permitido", http.StatusMethodNotAllowed)
		return
	}
}
