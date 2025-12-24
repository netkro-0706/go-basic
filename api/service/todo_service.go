package service

import (
	"uniqlo-api/api/models"
	"uniqlo-api/api/repository"
)

// TodoService 비즈니스 로직 레이어
type TodoService struct {
	repo repository.TodoRepository
}

// NewTodoService 새로운 서비스 생성
func NewTodoService(repo repository.TodoRepository) *TodoService {
	return &TodoService{
		repo: repo,
	}
}

// GetAllTodos 모든 TODO 조회
func (s *TodoService) GetAllTodos() []models.Todo {
	return s.repo.GetAll()
}

// GetTodoByID ID로 TODO 조회
func (s *TodoService) GetTodoByID(id int) (*models.Todo, error) {
	return s.repo.GetByID(id)
}

// CreateTodo 새로운 TODO 생성
func (s *TodoService) CreateTodo(req models.CreateTodoRequest) models.Todo {
	todo := models.Todo{
		Title:     req.Title,
		Completed: req.Completed,
	}
	return s.repo.Create(todo)
}

// UpdateTodo TODO 수정
func (s *TodoService) UpdateTodo(id int, req models.UpdateTodoRequest) (*models.Todo, error) {
	// 기존 TODO 조회
	existingTodo, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// 요청에 포함된 필드만 업데이트
	updatedTodo := *existingTodo
	if req.Title != nil {
		updatedTodo.Title = *req.Title
	}
	if req.Completed != nil {
		updatedTodo.Completed = *req.Completed
	}

	return s.repo.Update(id, updatedTodo)
}

// DeleteTodo TODO 삭제
func (s *TodoService) DeleteTodo(id int) error {
	return s.repo.Delete(id)
}

