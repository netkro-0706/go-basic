package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"strconv"
	"sync"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// 파일 기반 데이터 저장

type Todo struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

type TodoStore struct {
	mu      sync.RWMutex
	todos   []Todo
	nextID  int
	filePath string
}

func NewTodoStore(filePath string) *TodoStore {
	store := &TodoStore{
		todos:    make([]Todo, 0),
		nextID:   1,
		filePath: filePath,
	}
	
	// 파일에서 데이터 로드
	store.loadFromFile()
	
	return store
}

// 파일에서 데이터 로드
func (s *TodoStore) loadFromFile() {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 파일이 존재하지 않으면 빈 상태로 시작
	if _, err := os.Stat(s.filePath); os.IsNotExist(err) {
		return
	}

	data, err := ioutil.ReadFile(s.filePath)
	if err != nil {
		log.Printf("파일 읽기 오류: %v", err)
		return
	}

	if len(data) == 0 {
		return
	}

	if err := json.Unmarshal(data, &s.todos); err != nil {
		log.Printf("JSON 파싱 오류: %v", err)
		return
	}

	// nextID 설정 (가장 큰 ID + 1)
	maxID := 0
	for _, todo := range s.todos {
		if todo.ID > maxID {
			maxID = todo.ID
		}
	}
	s.nextID = maxID + 1
}

// 파일에 데이터 저장
func (s *TodoStore) saveToFile() error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	data, err := json.MarshalIndent(s.todos, "", "  ")
	if err != nil {
		return err
	}

	return ioutil.WriteFile(s.filePath, data, 0644)
}

func (s *TodoStore) GetAllTodos(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s.todos)
}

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

	// 파일에 저장
	if err := s.saveToFile(); err != nil {
		log.Printf("파일 저장 오류: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(todo)
}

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
	found := false
	for i, todo := range s.todos {
		if todo.ID == id {
			updatedTodo.ID = id
			s.todos[i] = updatedTodo
			found = true
			break
		}
	}
	s.mu.Unlock()

	if !found {
		http.Error(w, "Todo not found", http.StatusNotFound)
		return
	}

	// 파일에 저장
	if err := s.saveToFile(); err != nil {
		log.Printf("파일 저장 오류: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updatedTodo)
}

func (s *TodoStore) DeleteTodo(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	s.mu.Lock()
	found := false
	for i, todo := range s.todos {
		if todo.ID == id {
			s.todos = append(s.todos[:i], s.todos[i+1:]...)
			found = true
			break
		}
	}
	s.mu.Unlock()

	if !found {
		http.Error(w, "Todo not found", http.StatusNotFound)
		return
	}

	// 파일에 저장
	if err := s.saveToFile(); err != nil {
		log.Printf("파일 저장 오류: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func main() {
	store := NewTodoStore("todos.json")

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Route("/todos", func(r chi.Router) {
		r.Get("/", store.GetAllTodos)
		r.Post("/", store.CreateTodo)
		r.Get("/{id}", store.GetTodoByID)
		r.Put("/{id}", store.UpdateTodo)
		r.Delete("/{id}", store.DeleteTodo)
	})

	fmt.Println("=== REST API 서버 (파일 저장) ===")
	fmt.Println("서버가 http://localhost:8080 에서 실행됩니다.")
	fmt.Println("데이터는 todos.json 파일에 저장됩니다.")
	fmt.Println()

	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatal("서버 시작 실패:", err)
	}
}

