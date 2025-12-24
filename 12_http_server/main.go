package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

// HTTP 서버 기초 학습

// 1. 기본 핸들러 함수
func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "안녕하세요! Go HTTP 서버입니다.\n")
}

// 2. 요청 메서드 확인
func methodHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		fmt.Fprintf(w, "GET 요청을 받았습니다.\n")
	case http.MethodPost:
		fmt.Fprintf(w, "POST 요청을 받았습니다.\n")
	case http.MethodPut:
		fmt.Fprintf(w, "PUT 요청을 받았습니다.\n")
	case http.MethodDelete:
		fmt.Fprintf(w, "DELETE 요청을 받았습니다.\n")
	default:
		http.Error(w, "지원하지 않는 메서드입니다.", http.StatusMethodNotAllowed)
	}
}

// 3. 요청 정보 출력
func requestInfoHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "요청 정보:\n")
	fmt.Fprintf(w, "  Method: %s\n", r.Method)
	fmt.Fprintf(w, "  URL: %s\n", r.URL.Path)
	fmt.Fprintf(w, "  Query: %s\n", r.URL.RawQuery)
	fmt.Fprintf(w, "  RemoteAddr: %s\n", r.RemoteAddr)
}

// 4. 쿼리 파라미터 처리
func queryHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	age := r.URL.Query().Get("age")

	if name == "" {
		fmt.Fprintf(w, "name 파라미터가 필요합니다.\n")
		return
	}

	fmt.Fprintf(w, "안녕하세요, %s님!\n", name)
	if age != "" {
		fmt.Fprintf(w, "나이: %s세\n", age)
	}
}

// 5. JSON 응답 반환
func jsonHandler(w http.ResponseWriter, r *http.Request) {
	// 응답 데이터 구조체
	type Response struct {
		Message string    `json:"message"`
		Time    time.Time `json:"time"`
		Status  string    `json:"status"`
	}

	response := Response{
		Message: "JSON 응답입니다.",
		Time:    time.Now(),
		Status:  "success",
	}

	// JSON 인코딩
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// 6. POST 요청 본문 처리
func postHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST 메서드만 지원합니다.", http.StatusMethodNotAllowed)
		return
	}

	// 요청 본문 파싱
	type RequestBody struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}

	var body RequestBody

	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&body); err != nil {
		http.Error(w, "잘못된 요청 본문입니다.", http.StatusBadRequest)
		return
	}

	// 응답
	response := map[string]string{
		"message": "데이터를 성공적으로 받았습니다.",
		"name":    body.Name,
		"email":   body.Email,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// 7. 커스텀 핸들러 타입
type CustomHandler struct {
	Message string
}

func (h CustomHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "커스텀 핸들러: %s\n", h.Message)
}

// 8. 상태 코드 설정
func statusHandler(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")

	switch status {
	case "ok":
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "OK (200)\n")
	case "created":
		w.WriteHeader(http.StatusCreated)
		fmt.Fprintf(w, "Created (201)\n")
	case "notfound":
		http.Error(w, "Not Found", http.StatusNotFound)
	case "bad":
		http.Error(w, "Bad Request", http.StatusBadRequest)
	default:
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "기본 응답\n")
	}
}

func main() {
	fmt.Println("=== Go HTTP 서버 예제 ===")
	fmt.Println("서버가 http://localhost:8080 에서 실행됩니다.")
	fmt.Println()

	// 1. 기본 핸들러 등록
	http.HandleFunc("/", helloHandler)
	http.HandleFunc("/hello", helloHandler)

	// 2. 메서드 핸들러
	http.HandleFunc("/method", methodHandler)

	// 3. 요청 정보 핸들러
	http.HandleFunc("/info", requestInfoHandler)

	// 4. 쿼리 파라미터 핸들러
	http.HandleFunc("/query", queryHandler)

	// 5. JSON 응답 핸들러
	http.HandleFunc("/json", jsonHandler)

	// 6. POST 요청 핸들러
	http.HandleFunc("/post", postHandler)

	// 7. 커스텀 핸들러
	customHandler := CustomHandler{Message: "안녕하세요!"}
	http.Handle("/custom", customHandler)

	// 8. 상태 코드 핸들러
	http.HandleFunc("/status", statusHandler)

	// 서버 시작
	fmt.Println("사용 가능한 엔드포인트:")
	fmt.Println("  GET  http://localhost:8080/")
	fmt.Println("  GET  http://localhost:8080/info")
	fmt.Println("  GET  http://localhost:8080/query?name=홍길동&age=30")
	fmt.Println("  GET  http://localhost:8080/json")
	fmt.Println("  GET  http://localhost:8080/status?status=ok")
	fmt.Println("  POST http://localhost:8080/post (JSON body: {\"name\":\"홍길동\",\"email\":\"test@example.com\"})")
	fmt.Println()
	fmt.Println("서버를 중지하려면 Ctrl+C를 누르세요.")
	fmt.Println()

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("서버 시작 실패:", err)
	}
}

