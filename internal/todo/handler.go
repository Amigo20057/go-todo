package todo

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
)

type TodoHandler struct {
	todoService *TodoService 
}

func NewTodoHandler(repo *TodoService) *TodoHandler {
	return &TodoHandler{
		todoService: repo,
	}
}

//DEPRECATED
// func (todoHandler *TodoHandler) TodoRouter(w http.ResponseWriter, r *http.Request) {
// 	switch r.Method {
// 	case http.MethodGet:
// 		todoHandler.GetTodos(w,r)
// 	case http.MethodPost:
// 		todoHandler.CreateTodo(w,r)
// 	default:
// 		http.Error(w, "Method now allowed", http.StatusMethodNotAllowed)
// 	}
// }

func (todoHandler *TodoHandler) GetTodos(w http.ResponseWriter, r *http.Request) {
	data := todoHandler.todoService.getTodos()
	json.NewEncoder(w).Encode(data)
} 

func (todoHandler *TodoHandler) GetTodoById(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id") 

	if idStr == "" {
		http.Error(w, "Missing id parameter", http.StatusBadRequest)
		return
	}

	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid ID format", http.StatusBadRequest)
		return
	}

	todo, err := todoHandler.todoService.getTodoById(uint(id))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	json.NewEncoder(w).Encode(todo)
}

func (todoHandler *TodoHandler) CreateTodo(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer r.Body.Close()
	var result map[string]interface{}
	json.Unmarshal(body, &result)
	text := result["text"].(string) 
	todoHandler.todoService.createTodo(text)
}

func (todoHandler *TodoHandler) DeleteTodo(w http.ResponseWriter, r *http.Request) {
    idStr := r.PathValue("id") 

	if idStr == "" {
		http.Error(w, "Missing id parameter", http.StatusBadRequest)
		return
	}

	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid ID format", http.StatusBadRequest)
		return
	}

	todoHandler.todoService.deleteTodo(uint(id))
	w.WriteHeader(http.StatusNoContent)
}

func (todoHandler *TodoHandler) UpdateTodo(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	body, err := io.ReadAll(r.Body)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer r.Body.Close()
	var result map[string]interface{}
	json.Unmarshal(body, &result)
	text := result["text"].(string) 

	if idStr == "" {
		http.Error(w, "Missing id parameter", http.StatusBadRequest)
		return
	}

	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid ID format", http.StatusBadRequest)
		return
	}

	todo, err := todoHandler.todoService.updateTodo(uint(id), text)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	json.NewEncoder(w).Encode(todo)
}

func (todoHandler *TodoHandler) CompleteTodo(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id") 

	if idStr == "" {
		http.Error(w, "Missing id parameter", http.StatusBadRequest)
		return
	}

	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid ID format", http.StatusBadRequest)
		return
	}

	todo, err := todoHandler.todoService.completeTodo(uint(id))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	json.NewEncoder(w).Encode(todo)
}