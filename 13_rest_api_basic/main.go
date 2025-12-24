package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"
)

// REST API 기본 구현 (표준 라이브러리만 사용)

// Todo 구조체
type Todo struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

// Todo 저장소 (메모리 기반)
type TodoStore struct {
	mu    sync.RWMutex
	todos []Todo
	nextID int
}

func NewTodoStore() *TodoStore {
	return &TodoStore{
		todos:  make([]Todo, 0),
		nextID: 1,
	}
}

// GET /todos - 모든 TODO 조회
func (s *TodoStore) getAllTodos(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s.todos)
}

// GET /todos/:id - 특정 TODO 조회
func (s *TodoStore) getTodoByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// URL에서 ID 추출 (간단한 방법 - 실제로는 라우터 라이브러리 사용 권장)
	idStr := r.URL.Path[len("/todos/"):]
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
func (s *TodoStore) createTodo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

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

// PUT /todos/:id - TODO 수정
func (s *TodoStore) updateTodo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Path[len("/todos/"):]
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

// DELETE /todos/:id - TODO 삭제
func (s *TodoStore) deleteTodo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Path[len("/todos/"):]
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

// 라우터 함수
func (s *TodoStore) router(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	switch {
	case path == "/todos" || path == "/todos/":
		s.getAllTodos(w, r)
	case len(path) > len("/todos/") && path[:len("/todos/")] == "/todos/":
		switch r.Method {
		case http.MethodGet:
			s.getTodoByID(w, r)
		case http.MethodPut:
			s.updateTodo(w, r)
		case http.MethodDelete:
			s.deleteTodo(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	default:
		http.NotFound(w, r)
	}
}

func main() {
	store := NewTodoStore()

	http.HandleFunc("/todos", store.router)
	http.HandleFunc("/todos/", store.router)

	fmt.Println("=== REST API 서버 (표준 라이브러리) ===")
	fmt.Println("서버가 http://localhost:8080 에서 실행됩니다.")
	fmt.Println()
	fmt.Println("API 엔드포인트:")
	fmt.Println("  GET    http://localhost:8080/todos      - 모든 TODO 조회")
	fmt.Println("  GET    http://localhost:8080/todos/:id  - 특정 TODO 조회")
	fmt.Println("  POST   http://localhost:8080/todos      - TODO 생성")
	fmt.Println("  PUT    http://localhost:8080/todos/:id  - TODO 수정")
	fmt.Println("  DELETE http://localhost:8080/todos/:id  - TODO 삭제")
	fmt.Println()
	fmt.Println("예시:")
	fmt.Println(`  curl -X POST http://localhost:8080/todos -H "Content-Type: application/json" -d '{"title":"첫 번째 TODO","completed":false}'`)
	fmt.Println()

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("서버 시작 실패:", err)
	}
}

