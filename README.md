# Go 언어 REST API 서버 개발 학습 프로젝트

이 프로젝트는 Go 언어를 처음 배우는 분들을 위한 단계별 학습 자료입니다.

## 학습 계획

자세한 학습 계획은 [go-rest-api.plan.md](./go-rest-api.plan.md) 파일을 참고하세요.

## 프로젝트 구조

```
go/
├── 01_basics/              # 1단계: 변수, 상수, 데이터 타입
├── 02_functions/           # 함수 선언 및 사용법
├── 03_control_structures/  # 조건문, 반복문
├── 04_data_structures/     # 배열, 슬라이스, 맵
├── 05_structs_and_methods/ # 구조체, 메서드
├── 06_pointers/            # 포인터
├── 07_calculator/          # 실습: 계산기 프로그램
├── 08_interfaces/          # 2단계: 인터페이스
├── 09_error_handling/      # 에러 처리
├── 10_goroutines_channels/ # 고루틴, 채널
├── 11_packages/            # 패키지와 모듈
├── 12_http_server/         # 3단계: HTTP 서버 기초
├── 13_rest_api_basic/      # 4단계: REST API (표준 라이브러리)
├── 14_rest_api_router/     # REST API (chi 라우터)
├── 15_file_storage/        # 5단계: 파일 저장
├── 16_middleware/          # 미들웨어
├── api/                    # 6단계: 구조화된 프로젝트
│   ├── handlers/           # HTTP 핸들러
│   ├── models/             # 데이터 모델
│   ├── repository/         # 데이터 저장소
│   ├── service/            # 비즈니스 로직
│   └── middleware/         # 미들웨어
├── utils/                  # 유틸리티 패키지
├── go.mod                  # Go 모듈 파일
└── README.md
```

## 각 예제 실행 방법

각 디렉토리로 이동한 후 `go run main.go` 명령어로 실행할 수 있습니다.

예시:

```bashs
cd 01_basics
go run main.go
```

## 1단계 학습 예제 실행 순서

1. **기본 문법 (01_basics)**

   ```bash
   cd 01_basics
   go run main.go
   ```

2. **함수 (02_functions)**

   ```bash
   cd 02_functions
   go run main.go
   ```

3. **제어 구조 (03_control_structures)**

   ```bash
   cd 03_control_structures
   go run main.go
   ```

4. **데이터 구조 (04_data_structures)**

   ```bash
   cd 04_data_structures
   go run main.go
   ```

5. **구조체와 메서드 (05_structs_and_methods)**

   ```bash
   cd 05_structs_and_methods
   go run main.go
   ```

6. **포인터 (06_pointers)**

   ```bash
   cd 06_pointers
   go run main.go
   ```

7. **실습: 계산기 (07_calculator)**
   ```bash
   cd 07_calculator
   go run main.go 10 + 5
   go run main.go 20 - 8
   go run main.go 6 * 7
   go run main.go 100 / 4
   ```

## 학습 단계별 실행 가이드

### 1단계: Go 언어 기초

1. **기본 문법 (01_basics)**

   ```bash
   cd 01_basics
   go run main.go
   ```

2. **함수 (02_functions)**

   ```bash
   cd 02_functions
   go run main.go
   ```

3. **제어 구조 (03_control_structures)**

   ```bash
   cd 03_control_structures
   go run main.go
   ```

4. **데이터 구조 (04_data_structures)**

   ```bash
   cd 04_data_structures
   go run main.go
   ```

5. **구조체와 메서드 (05_structs_and_methods)**

   ```bash
   cd 05_structs_and_methods
   go run main.go
   ```

6. **포인터 (06_pointers)**

   ```bash
   cd 06_pointers
   go run main.go
   ```

7. **실습: 계산기 (07_calculator)**
   ```bash
   cd 07_calculator
   go run main.go 10 + 5
   go run main.go 20 - 8
   go run main.go 6 * 7
   go run main.go 100 / 4
   ```

### 2단계: Go 고급 기능

8. **인터페이스 (08_interfaces)**

   ```bash
   cd 08_interfaces
   go run main.go
   ```

9. **에러 처리 (09_error_handling)**

   ```bash
   cd 09_error_handling
   go run main.go
   ```

10. **고루틴과 채널 (10_goroutines_channels)**

    ```bash
    cd 10_goroutines_channels
    go run main.go
    ```

11. **패키지와 모듈 (11_packages)**
    ```bash
    cd 11_packages
    go run main.go
    ```

### 3단계: HTTP 서버 기초

12. **HTTP 서버 (12_http_server)**
    ```bash
    cd 12_http_server
    go run main.go
    # 브라우저에서 http://localhost:8080 접속
    ```

### 4단계: REST API 구현

13. **REST API (표준 라이브러리) (13_rest_api_basic)**

    ```bash
    cd 13_rest_api_basic
    go run main.go
    # 다른 터미널에서:
    # curl -X POST http://localhost:8080/todos -H "Content-Type: application/json" -d '{"title":"첫 번째 TODO","completed":false}'
    # curl http://localhost:8080/todos/1
    ```

14. **REST API (chi 라우터) (14_rest_api_router)**
    ```bash
    cd 14_rest_api_router
    go run main.go
    ```

### 5단계: 데이터 저장 및 미들웨어

15. **파일 저장 (15_file_storage)**

    ```bash
    cd 15_file_storage
    go run main.go
    # todos.json 파일에 데이터가 저장됨
    ```

16. **미들웨어 (16_middleware)**
    ```bash
    cd 16_middleware
    go run main.go
    # 인증 키가 필요: curl -H "X-API-Key: secret-key" http://localhost:8080/todos
    ```

### 6단계: 구조화된 프로젝트

17. **최종 프로젝트 (api/)**
    ```bash
    cd api
    go run main.go
    # 모든 기능이 레이어 분리되어 구조화된 프로젝트
    ```

## 최종 프로젝트 구조 설명

`api/` 디렉토리는 학습한 모든 내용을 적용한 구조화된 프로젝트입니다:

- **models/**: 데이터 모델 정의
- **repository/**: 데이터 저장소 레이어 (인터페이스 기반)
- **service/**: 비즈니스 로직 레이어
- **handlers/**: HTTP 요청/응답 처리 레이어
- **middleware/**: 미들웨어 함수들

이 구조는 확장 가능하고 테스트하기 쉬운 Go 프로젝트의 모범 사례를 따릅니다.

## 참고 자료

- [Go 공식 튜토리얼](https://go.dev/doc/tutorial/)
- [Go Tour](https://go.dev/tour/)
- [Go 언어 한국어 문서](https://go-tour-kr.appspot.com/)
