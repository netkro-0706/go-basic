package main

import "fmt"

// 1단계: Go 언어 기초
// 변수, 상수, 데이터 타입 학습

func main() {
	fmt.Println("=== Go 기본 문법 예제 ===")
	fmt.Println()

	// 1. 변수 선언 방법
	fmt.Println("1. 변수 선언:")
	
	// 방법 1: var 키워드 사용 (타입 명시)
	var name string = "Go"
	fmt.Printf("  var name string = %s\n", name)
	
	// 방법 2: 타입 추론 (타입 생략)
	var age = 30
	fmt.Printf("  var age = %d\n", age)
	
	// 방법 3: 짧은 선언 (:=)
	country := "Korea"
	fmt.Printf("  country := %s\n", country)
	
	// 방법 4: 여러 변수 동시 선언
	var x, y int = 1, 2
	fmt.Printf("  x, y = %d, %d\n", x, y)
	
	a, b := 3, 4
	fmt.Printf("  a, b := %d, %d\n\n", a, b)

	// 2. 상수 선언
	fmt.Println("2. 상수 선언:")
	const pi float64 = 3.14159
	const greeting = "Hello, Go!"
	
	// 여러 상수 선언
	const (
		monday    = 1
		tuesday   = 2
		wednesday = 3
	)
	
	fmt.Printf("  pi = %.2f\n", pi)
	fmt.Printf("  greeting = %s\n", greeting)
	fmt.Printf("  monday = %d\n\n", monday)

	// 3. 기본 데이터 타입
	fmt.Println("3. 기본 데이터 타입:")
	
	// 정수 타입
	var intVal int = 42
	var int8Val int8 = 127
	var int16Val int16 = 32767
	var int32Val int32 = 2147483647
	var int64Val int64 = 9223372036854775807
	
	fmt.Printf("  int: %d\n", intVal)
	fmt.Printf("  int8: %d\n", int8Val)
	fmt.Printf("  int16: %d\n", int16Val)
	fmt.Printf("  int32: %d\n", int32Val)
	fmt.Printf("  int64: %d\n\n", int64Val)
	
	// 부호 없는 정수
	var uintVal uint = 42
	var uint8Val uint8 = 255
	fmt.Printf("  uint: %d\n", uintVal)
	fmt.Printf("  uint8: %d\n\n", uint8Val)
	
	// 실수 타입
	var float32Val float32 = 3.14
	var float64Val float64 = 3.141592653589793
	fmt.Printf("  float32: %.2f\n", float32Val)
	fmt.Printf("  float64: %.15f\n\n", float64Val)
	
	// 불리언 타입
	var isTrue bool = true
	var isFalse bool = false
	fmt.Printf("  bool: %t, %t\n\n", isTrue, isFalse)
	
	// 문자열 타입
	var str1 string = "문자열"
	str2 := "String"
	fmt.Printf("  string: %s, %s\n\n", str1, str2)

	// 4. 제로 값 (Zero Value)
	// 변수를 선언만 하고 값을 할당하지 않으면 각 타입의 제로 값이 할당됨
	fmt.Println("4. 제로 값 (Zero Value):")
	var zeroInt int
	var zeroFloat float64
	var zeroBool bool
	var zeroString string
	fmt.Printf("  int의 제로 값: %d\n", zeroInt)
	fmt.Printf("  float64의 제로 값: %.2f\n", zeroFloat)
	fmt.Printf("  bool의 제로 값: %t\n", zeroBool)
	fmt.Printf("  string의 제로 값: '%s' (빈 문자열)\n", zeroString)
}

