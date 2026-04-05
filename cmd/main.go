package main

import (
	"log"
	"net/http"
	"todo/internal/todo"
)

func main() {
	repository := todo.NewTodoRepository()
	service := todo.NewTodoService(repository)
	handler := todo.NewTodoHandler(service)

	//DEPRECATED
	// http.HandleFunc("/todo", handler.TodRouter)

	http.HandleFunc("GET /", handler.GetTodos)
	http.HandleFunc("GET /{id}", handler.GetTodoById)
	http.HandleFunc("POST /", handler.CreateTodo)
	http.HandleFunc("DELETE /{id}", handler.DeleteTodo)
	http.HandleFunc("PATCH /{id}", handler.UpdateTodo)
	http.HandleFunc("PATCH /complete/{id}", handler.CompleteTodo)

	addr := ":8080"
	log.Printf("Starting server on %s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}