package utils

import "fmt"

// 패키지 초기화 함수 (자동으로 실행됨)
func init() {
	fmt.Println("utils 패키지가 초기화되었습니다.")
}

// 공개 함수 (대문자로 시작)
// Add 함수는 두 정수를 더합니다
func Add(a, b int) int {
	return a + b
}

// Multiply 함수는 두 정수를 곱합니다
func Multiply(a, b int) int {
	return a * b
}

// Calculate 함수는 복잡한 계산을 수행합니다
func Calculate(x, y int) int {
	return Add(x, y) * Multiply(2, 3)
}

// 비공개 함수 (소문자로 시작)
// 이 함수는 같은 패키지 내에서만 사용 가능
func subtract(a, b int) int {
	return a - b
}

