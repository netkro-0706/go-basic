package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// 미들웨어 구현 예제

type Todo struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

type TodoStore struct {
	todos  []Todo
	nextID int
}

func NewTodoStore() *TodoStore {
	return &TodoStore{
		todos:  make([]Todo, 0),
		nextID: 1,
	}
}

// 커스텀 로깅 미들웨어
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// 응답을 가로채기 위한 ResponseWriter 래퍼
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

		// 다음 핸들러 실행
		next.ServeHTTP(ww, r)

		// 요청 로그 출력
		log.Printf(
			"[%s] %s %s %d %s %s",
			time.Now().Format("2006-01-02 15:04:05"),
			r.Method,
			r.URL.Path,
			ww.Status(),
			time.Since(start),
			r.RemoteAddr,
		)
	})
}

// CORS 미들웨어
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 허용할 오리진 (실제 운영 환경에서는 환경 변수로 관리)
		origin := r.Header.Get("Origin")
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		} else {
			w.Header().Set("Access-Control-Allow-Origin", "*")
		}

		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Max-Age", "3600")

		// OPTIONS 요청 처리 (preflight)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// 인증 미들웨어 (간단한 API 키 검증)
func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiKey := r.Header.Get("X-API-Key")
		expectedKey := os.Getenv("API_KEY")
		
		// 환경 변수가 설정되지 않았으면 기본값 사용 (개발용)
		if expectedKey == "" {
			expectedKey = "secret-key"
		}

		if apiKey != expectedKey {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// 요청 본문 크기 제한 미들웨어
func bodyLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1048576) // 1MB 제한
		next.ServeHTTP(w, r)
	})
}

func (s *TodoStore) GetAllTodos(w http.ResponseWriter, r *http.Request) {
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

	todo.ID = s.nextID
	s.nextID++
	s.todos = append(s.todos, todo)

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

func (s *TodoStore) DeleteTodo(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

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

	r := chi.NewRouter()

	// 기본 미들웨어
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(loggingMiddleware)
	r.Use(corsMiddleware)
	r.Use(bodyLimitMiddleware)
	r.Use(middleware.Recoverer)

	// 공개 라우트 (인증 불필요)
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "OK")
	})

	// 인증이 필요한 라우트
	r.Route("/todos", func(r chi.Router) {
		// 인증 미들웨어 적용
		r.Use(authMiddleware)

		r.Get("/", store.GetAllTodos)
		r.Post("/", store.CreateTodo)
		r.Get("/{id}", store.GetTodoByID)
		r.Put("/{id}", store.UpdateTodo)
		r.Delete("/{id}", store.DeleteTodo)
	})

	fmt.Println("=== REST API 서버 (미들웨어) ===")
	fmt.Println("서버가 http://localhost:8080 에서 실행됩니다.")
	fmt.Println()
	fmt.Println("인증이 필요한 엔드포인트는 X-API-Key 헤더가 필요합니다:")
	fmt.Println("  curl -H \"X-API-Key: secret-key\" http://localhost:8080/todos")
	fmt.Println()
	fmt.Println("공개 엔드포인트:")
	fmt.Println("  curl http://localhost:8080/health")
	fmt.Println()

	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatal("서버 시작 실패:", err)
	}
}

