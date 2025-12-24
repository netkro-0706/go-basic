package repository

import (
	"sync"

	"uniqlo-api/api/models"
)

// TodoRepository 인터페이스
type TodoRepository interface {
	GetAll() []models.Todo
	GetByID(id int) (*models.Todo, error)
	Create(todo models.Todo) models.Todo
	Update(id int, todo models.Todo) (*models.Todo, error)
	Delete(id int) error
}

// MemoryTodoRepository 메모리 기반 저장소 구현
type MemoryTodoRepository struct {
	mu    sync.RWMutex
	todos []models.Todo
	nextID int
}

// NewMemoryTodoRepository 새로운 메모리 저장소 생성
func NewMemoryTodoRepository() *MemoryTodoRepository {
	return &MemoryTodoRepository{
		todos:  make([]models.Todo, 0),
		nextID: 1,
	}
}

func (r *MemoryTodoRepository) GetAll() []models.Todo {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]models.Todo, len(r.todos))
	copy(result, r.todos)
	return result
}

func (r *MemoryTodoRepository) GetByID(id int) (*models.Todo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, todo := range r.todos {
		if todo.ID == id {
			return &todo, nil
		}
	}

	return nil, ErrTodoNotFound
}

func (r *MemoryTodoRepository) Create(todo models.Todo) models.Todo {
	r.mu.Lock()
	defer r.mu.Unlock()

	todo.ID = r.nextID
	r.nextID++
	r.todos = append(r.todos, todo)
	return todo
}

func (r *MemoryTodoRepository) Update(id int, updatedTodo models.Todo) (*models.Todo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i, todo := range r.todos {
		if todo.ID == id {
			updatedTodo.ID = id
			r.todos[i] = updatedTodo
			return &r.todos[i], nil
		}
	}

	return nil, ErrTodoNotFound
}

func (r *MemoryTodoRepository) Delete(id int) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i, todo := range r.todos {
		if todo.ID == id {
			r.todos = append(r.todos[:i], r.todos[i+1:]...)
			return nil
		}
	}

	return ErrTodoNotFound
}

