package main

import (
	"fmt"
	"os"
	"strconv"
)

// 실습: 간단한 계산기 프로그램
// 지금까지 배운 개념들을 활용하여 계산기를 만들어봅시다.

func main() {
	if len(os.Args) < 4 {
		printUsage()
		return
	}

	// 명령줄 인자 파싱
	num1, err1 := strconv.ParseFloat(os.Args[1], 64)
	operator := os.Args[2]
	num2, err2 := strconv.ParseFloat(os.Args[3], 64)

	if err1 != nil || err2 != nil {
		fmt.Println("오류: 숫자를 올바르게 입력해주세요.")
		printUsage()
		return
	}

	// 계산 수행
	result, err := calculate(num1, operator, num2)
	if err != nil {
		fmt.Printf("오류: %v\n", err)
		printUsage()
		return
	}

	// 결과 출력
	fmt.Printf("결과: %.2f %s %.2f = %.2f\n", num1, operator, num2, result)
}

func printUsage() {
	fmt.Println("사용법: go run main.go <숫자1> <연산자> <숫자2>")
	fmt.Println("연산자: +, -, *, /")
	fmt.Println("예시: go run main.go 10 + 5")
}

// Calculator 구조체 정의
type Calculator struct{}

// calculate 함수는 연산을 수행합니다.
func calculate(a float64, operator string, b float64) (float64, error) {
	calc := Calculator{}

	switch operator {
	case "+":
		return calc.Add(a, b), nil
	case "-":
		return calc.Subtract(a, b), nil
	case "*":
		return calc.Multiply(a, b), nil
	case "/":
		if b == 0 {
			return 0, fmt.Errorf("0으로 나눌 수 없습니다")
		}
		return calc.Divide(a, b), nil
	default:
		return 0, fmt.Errorf("지원하지 않는 연산자: %s", operator)
	}
}

// Calculator의 메서드들
func (c Calculator) Add(a, b float64) float64 {
	return a + b
}

func (c Calculator) Subtract(a, b float64) float64 {
	return a - b
}

func (c Calculator) Multiply(a, b float64) float64 {
	return a * b
}

func (c Calculator) Divide(a, b float64) float64 {
	return a / b
}

