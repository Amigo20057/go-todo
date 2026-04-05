package todo

type TodoService struct {
	todoRepository *TodoRepository
}

func NewTodoService(repo *TodoRepository) *TodoService {
	return &TodoService{
		todoRepository: repo,
	}
}

func (todoService *TodoService) getTodos() []Todo {
	return todoService.todoRepository.GetTodos()
}

func (todoService *TodoService) getTodoById(id uint) (Todo, error) {
	return todoService.todoRepository.GetTodoById(id)
}

func (todoService *TodoService) createTodo(text string)  {
	todoService.todoRepository.CreateTodo(text)
}

func (todoService *TodoService) updateTodo(id uint,text string) (Todo, error) {
	return todoService.todoRepository.UpdateTodo(id, text)
}


func (todoService *TodoService) deleteTodo(id uint) {
	todoService.todoRepository.DeleteTodo(id)
}

func (todoService *TodoService) completeTodo(id uint) (Todo, error) {
	return todoService.todoRepository.CompleteTodo(id)
}