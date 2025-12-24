package main

import (
	"log"
	"net/http"

	"uniqlo-api/api/handlers"
	"uniqlo-api/api/middleware"
	"uniqlo-api/api/repository"
	"uniqlo-api/api/service"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
)

func main() {
	// 레포지토리 초기화 (메모리 기반)
	repo := repository.NewMemoryTodoRepository()

	// 서비스 초기화
	todoService := service.NewTodoService(repo)

	// 핸들러 초기화
	todoHandler := handlers.NewTodoHandler(todoService)

	// 라우터 설정
	r := chi.NewRouter()

	// 미들웨어
	r.Use(chiMiddleware.RequestID)
	r.Use(chiMiddleware.RealIP)
	r.Use(middleware.Logging)
	r.Use(middleware.CORS)
	r.Use(chiMiddleware.Recoverer)

	// 라우트 정의
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	r.Route("/api/v1/todos", func(r chi.Router) {
		r.Get("/", todoHandler.GetAllTodos)
		r.Post("/", todoHandler.CreateTodo)
		r.Get("/{id}", todoHandler.GetTodoByID)
		r.Put("/{id}", todoHandler.UpdateTodo)
		r.Delete("/{id}", todoHandler.DeleteTodo)
	})

	log.Println("서버가 http://localhost:8080 에서 실행됩니다.")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatal("서버 시작 실패:", err)
	}
}

