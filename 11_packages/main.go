package main

import (
	"fmt"
	"uniqlo-api/utils" // 같은 모듈 내의 패키지 임포트
)

// 패키지와 모듈 학습

func main() {
	fmt.Println("=== Go 패키지와 모듈 예제 ===")
	fmt.Println()

	// 1. 같은 모듈 내의 패키지 사용
	fmt.Println("1. 같은 모듈 내의 패키지 사용:")
	
	sum := utils.Add(10, 20)
	fmt.Printf("  utils.Add(10, 20) = %d\n", sum)

	product := utils.Multiply(5, 6)
	fmt.Printf("  utils.Multiply(5, 6) = %d\n", product)

	result := utils.Calculate(100, 200)
	fmt.Printf("  utils.Calculate(100, 200) = %d\n", result)
	fmt.Println()

	// 2. 외부 패키지 사용 예시 (주석)
	// Go 표준 라이브러리나 외부 라이브러리는 go.mod에 추가 후 사용
	// 예: go get github.com/gorilla/mux
	
	fmt.Println("2. 패키지 임포트 규칙:")
	fmt.Println("  - 표준 라이브러리: import \"fmt\"")
	fmt.Println("  - 로컬 패키지: import \"uniqlo-api/utils\"")
	fmt.Println("  - 외부 패키지: go get 후 import")
	fmt.Println()

	// 3. 패키지 초기화 함수 (init)
	// utils 패키지의 init() 함수가 자동으로 실행됨
	fmt.Println("3. 패키지 초기화:")
	fmt.Println("  utils 패키지의 init() 함수가 실행되었습니다.")
	fmt.Println()

	// 4. 패키지의 공개/비공개 규칙
	fmt.Println("4. 패키지 공개/비공개 규칙:")
	fmt.Println("  - 대문자로 시작: 공개 (다른 패키지에서 사용 가능)")
	fmt.Println("  - 소문자로 시작: 비공개 (같은 패키지 내에서만 사용)")
	fmt.Println("  - 예: Add()는 공개, add()는 비공개")
}

