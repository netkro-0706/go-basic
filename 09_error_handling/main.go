package main

import (
	"errors"
	"fmt"
	"math"
	"strconv"
)

// 에러 처리(Error Handling) 학습

func main() {
	fmt.Println("=== Go 에러 처리 예제 ===")
	fmt.Println()

	// 1. 기본 에러 처리
	fmt.Println("1. 기본 에러 처리:")
	result, err := divide(10, 2)
	if err != nil {
		fmt.Printf("  오류: %v\n", err)
	} else {
		fmt.Printf("  10 / 2 = %.2f\n", result)
	}

	result, err = divide(10, 0)
	if err != nil {
		fmt.Printf("  오류: %v\n", err)
	} else {
		fmt.Printf("  결과: %.2f\n", result)
	}
	fmt.Println()

	// 2. errors.New()를 사용한 에러 생성
	fmt.Println("2. errors.New()를 사용한 에러 생성:")
	err = validateAge(-5)
	if err != nil {
		fmt.Printf("  나이 검증 오류: %v\n", err)
	}

	err = validateAge(25)
	if err != nil {
		fmt.Printf("  나이 검증 오류: %v\n", err)
	} else {
		fmt.Println("  나이 검증 성공")
	}
	fmt.Println()

	// 3. fmt.Errorf()를 사용한 에러 생성 (포맷팅)
	fmt.Println("3. fmt.Errorf()를 사용한 에러 생성:")
	err = processNumber("123")
	if err != nil {
		fmt.Printf("  처리 오류: %v\n", err)
	}

	err = processNumber("abc")
	if err != nil {
		fmt.Printf("  처리 오류: %v\n", err)
	}
	fmt.Println()

	// 4. 커스텀 에러 타입
	fmt.Println("4. 커스텀 에러 타입:")
	err = calculateSquareRoot(-4)
	if err != nil {
		// 타입 단언을 사용하여 커스텀 에러 접근
		if mathError, ok := err.(MathError); ok {
			fmt.Printf("  수학 오류 - 코드: %d, 메시지: %s\n", mathError.Code, mathError.Message)
		} else {
			fmt.Printf("  일반 오류: %v\n", err)
		}
	}

	err = calculateSquareRoot(16)
	if err != nil {
		fmt.Printf("  오류: %v\n", err)
	} else {
		fmt.Println("  계산 성공: √16 = 4")
	}
	fmt.Println()

	// 5. 에러 체이닝 (Error Wrapping)
	fmt.Println("5. 에러 체이닝:")
	err = processUserInput("invalid")
	if err != nil {
		fmt.Printf("  처리 오류: %v\n", err)
		// errors.Unwrap()으로 원래 에러 확인 가능 (Go 1.13+)
	}
	fmt.Println()

	// 6. 여러 에러 처리 패턴
	fmt.Println("6. 여러 에러 처리 패턴:")
	
	// 패턴 1: 에러만 확인
	if err := simpleOperation(); err != nil {
		fmt.Printf("  오류 발생: %v\n", err)
	}

	// 패턴 2: 결과와 에러 모두 확인
	value, err := operationWithReturn()
	if err != nil {
		fmt.Printf("  오류: %v\n", err)
	} else {
		fmt.Printf("  결과: %d\n", value)
	}

	// 패턴 3: 에러 무시 (권장하지 않음, 예제용)
	_ = operationWithReturn()
	fmt.Println()

	// 7. panic과 recover
	fmt.Println("7. panic과 recover:")
	safeDivide(10, 2)
	safeDivide(10, 0) // panic 발생하지만 recover로 처리
	fmt.Println("  프로그램이 계속 실행됩니다.")
}

// 1. 기본 에러 반환
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("0으로 나눌 수 없습니다")
	}
	return a / b, nil
}

// 2. errors.New()를 사용한 에러 생성
func validateAge(age int) error {
	if age < 0 {
		return errors.New("나이는 음수일 수 없습니다")
	}
	if age > 150 {
		return errors.New("나이는 150을 초과할 수 없습니다")
	}
	return nil
}

// 3. fmt.Errorf()를 사용한 포맷팅된 에러
func processNumber(str string) error {
	num, err := strconv.Atoi(str)
	if err != nil {
		return fmt.Errorf("숫자 변환 실패 '%s': %w", str, err)
	}
	if num < 0 {
		return fmt.Errorf("음수는 처리할 수 없습니다: %d", num)
	}
	fmt.Printf("  처리된 숫자: %d\n", num)
	return nil
}

// 4. 커스텀 에러 타입
type MathError struct {
	Code    int
	Message string
}

func (e MathError) Error() string {
	return fmt.Sprintf("MathError[%d]: %s", e.Code, e.Message)
}

func calculateSquareRoot(num float64) error {
	if num < 0 {
		return MathError{
			Code:    1001,
			Message: "음수의 제곱근을 계산할 수 없습니다",
		}
	}
	_ = math.Sqrt(num) // 실제 계산은 생략
	return nil
}

// 5. 에러 체이닝 (Error Wrapping)
func processUserInput(input string) error {
	if input == "" {
		return fmt.Errorf("입력 처리 실패: %w", errors.New("빈 문자열입니다"))
	}
	return nil
}

// 6. 에러 처리 패턴 예제
func simpleOperation() error {
	return errors.New("간단한 오류")
}

func operationWithReturn() (int, error) {
	return 42, nil
}

// 7. panic과 recover
func safeDivide(a, b float64) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("  panic 복구: %v\n", r)
		}
	}()

	if b == 0 {
		panic("0으로 나누려고 시도했습니다")
	}
	result := a / b
	fmt.Printf("  %.2f / %.2f = %.2f\n", a, b, result)
}

