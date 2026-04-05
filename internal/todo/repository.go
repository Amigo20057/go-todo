package todo

import (
	"errors"
	"sync"
)

type TodoRepository struct {
	todos []Todo
	mu sync.Mutex
	nextId uint
}

func NewTodoRepository() *TodoRepository {
	return &TodoRepository{
		todos: []Todo{},
		nextId: 1,
	}
}


func (r *TodoRepository) GetTodos() []Todo {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	return append([]Todo(nil), r.todos...)
}

func (r *TodoRepository) GetTodoById(id uint) (Todo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, t := range r.todos {
		if t.Id == id {
			return t, nil 
		}
	}

	return Todo{}, errors.New("todo not found")
}

func (r *TodoRepository) CreateTodo(text string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if len(text) == 0 {
		return errors.New("text empty")
	}

	newTodo := Todo{
		Id:   r.nextId,
		Text: text,
	}

	r.todos = append(r.todos, newTodo)
	r.nextId++
	
	return nil
}

func (r *TodoRepository) DeleteTodo(id uint) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i, t := range r.todos {
		if t.Id == id {
			r.todos = append(r.todos[:i], r.todos[i+1:]...)
			return nil
		}
	}

	return errors.New("todo not found")
}

func (r *TodoRepository) UpdateTodo(id uint, text string) (Todo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i := range r.todos {
		if r.todos[i].Id == id {
			r.todos[i].Text = text
			
			return r.todos[i], nil
		}
	}

	return Todo{}, errors.New("todo not found")
}

func (r *TodoRepository) CompleteTodo(id uint) (Todo, error){
	r.mu.Lock()
	defer r.mu.Unlock()

	for i := range r.todos {
		if r.todos[i].Id == id {
			r.todos[i].Completed = true
			
			return r.todos[i], nil
		}
	}

	return Todo{}, errors.New("todo not found")
}