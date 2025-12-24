package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// REST API 구현 (chi 라우터 사용)

// Todo 구조체
type Todo struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

// Todo 저장소
type TodoStore struct {
	mu     sync.RWMutex
	todos  []Todo
	nextID int
}

func NewTodoStore() *TodoStore {
	return &TodoStore{
		todos:  make([]Todo, 0),
		nextID: 1,
	}
}

// GET /todos - 모든 TODO 조회
func (s *TodoStore) GetAllTodos(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(s.todos); err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}

// GET /todos/{id} - 특정 TODO 조회
func (s *TodoStore) GetTodoByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, todo := range s.todos {
		if todo.ID == id {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(todo)
			return
		}
	}

	http.Error(w, "Todo not found", http.StatusNotFound)
}

// POST /todos - 새로운 TODO 생성
func (s *TodoStore) CreateTodo(w http.ResponseWriter, r *http.Request) {
	var todo Todo
	if err := json.NewDecoder(r.Body).Decode(&todo); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	s.mu.Lock()
	todo.ID = s.nextID
	s.nextID++
	s.todos = append(s.todos, todo)
	s.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(todo)
}

// PUT /todos/{id} - TODO 수정
func (s *TodoStore) UpdateTodo(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var updatedTodo Todo
	if err := json.NewDecoder(r.Body).Decode(&updatedTodo); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	for i, todo := range s.todos {
		if todo.ID == id {
			updatedTodo.ID = id
			s.todos[i] = updatedTodo
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(updatedTodo)
			return
		}
	}

	http.Error(w, "Todo not found", http.StatusNotFound)
}

// DELETE /todos/{id} - TODO 삭제
func (s *TodoStore) DeleteTodo(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	for i, todo := range s.todos {
		if todo.ID == id {
			s.todos = append(s.todos[:i], s.todos[i+1:]...)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	http.Error(w, "Todo not found", http.StatusNotFound)
}

func main() {
	store := NewTodoStore()

	// chi 라우터 생성
	r := chi.NewRouter()

	// 미들웨어 추가
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// 라우트 정의
	r.Route("/todos", func(r chi.Router) {
		r.Get("/", store.GetAllTodos)
		r.Post("/", store.CreateTodo)
		r.Get("/{id}", store.GetTodoByID)
		r.Put("/{id}", store.UpdateTodo)
		r.Delete("/{id}", store.DeleteTodo)
	})

	fmt.Println("=== REST API 서버 (chi 라우터) ===")
	fmt.Println("서버가 http://localhost:8080 에서 실행됩니다.")
	fmt.Println()
	fmt.Println("API 엔드포인트:")
	fmt.Println("  GET    http://localhost:8080/todos      - 모든 TODO 조회")
	fmt.Println("  GET    http://localhost:8080/todos/{id} - 특정 TODO 조회")
	fmt.Println("  POST   http://localhost:8080/todos      - TODO 생성")
	fmt.Println("  PUT    http://localhost:8080/todos/{id} - TODO 수정")
	fmt.Println("  DELETE http://localhost:8080/todos/{id} - TODO 삭제")
	fmt.Println()
	fmt.Println("예시:")
	fmt.Println(`  curl -X POST http://localhost:8080/todos -H "Content-Type: application/json" -d '{"title":"첫 번째 TODO","completed":false}'`)
	fmt.Println(`  curl http://localhost:8080/todos/1`)
	fmt.Println()

	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatal("서버 시작 실패:", err)
	}
}

