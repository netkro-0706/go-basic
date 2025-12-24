package main

import "fmt"

// 함수 선언 및 사용법 학습

func main() {
	fmt.Println("=== Go 함수 예제 ===")
	fmt.Println()

	// 1. 기본 함수 호출
	fmt.Println("1. 기본 함수:")
	greet()
	fmt.Println()

	// 2. 매개변수가 있는 함수
	fmt.Println("2. 매개변수가 있는 함수:")
	sayHello("Go 언어")
	fmt.Println()

	// 3. 반환값이 있는 함수
	fmt.Println("3. 반환값이 있는 함수:")
	sum := add(10, 20)
	fmt.Printf("  10 + 20 = %d\n\n", sum)

	// 4. 여러 값을 반환하는 함수
	fmt.Println("4. 여러 값을 반환하는 함수:")
	quotient, remainder := divide(17, 5)
	fmt.Printf("  17 / 5 = %d (나머지: %d)\n\n", quotient, remainder)

	// 5. 명명된 반환값 (Named Return Values)
	fmt.Println("5. 명명된 반환값:")
	result := calculate(10, 3)
	fmt.Printf("  calculate(10, 3) = %d\n\n", result)

	// 6. 가변 인자 함수 (Variadic Functions)
	fmt.Println("6. 가변 인자 함수:")
	total := sumAll(1, 2, 3, 4, 5)
	fmt.Printf("  sumAll(1,2,3,4,5) = %d\n\n", total)

	// 7. 익명 함수 (Anonymous Functions)
	fmt.Println("7. 익명 함수:")
	anonymous := func(x, y int) int {
		return x * y
	}
	fmt.Printf("  anonymous(5, 6) = %d\n\n", anonymous(5, 6))

	// 8. 클로저 (Closure)
	fmt.Println("8. 클로저:")
	counter := makeCounter()
	fmt.Printf("  counter() = %d\n", counter())
	fmt.Printf("  counter() = %d\n", counter())
	fmt.Printf("  counter() = %d\n", counter())
}

// 1. 기본 함수 (매개변수와 반환값 없음)
func greet() {
	fmt.Println("  안녕하세요! Go 언어를 배우고 있습니다.")
}

// 2. 매개변수가 있는 함수
func sayHello(name string) {
	fmt.Printf("  안녕하세요, %s!\n", name)
}

// 3. 반환값이 있는 함수
func add(a, b int) int {
	return a + b
}

// 4. 여러 값을 반환하는 함수
func divide(a, b int) (int, int) {
	quotient := a / b
	remainder := a % b
	return quotient, remainder
}

// 5. 명명된 반환값 (Named Return Values)
// 반환 타입에 이름을 지정하면 함수 시작 시 해당 이름의 변수가 자동으로 선언됨
func calculate(a, b int) (result int) {
	result = a * b + 1
	return // result 변수를 자동으로 반환
}

// 6. 가변 인자 함수 (Variadic Functions)
// ...int는 0개 이상의 int 값을 받을 수 있음
func sumAll(numbers ...int) int {
	total := 0
	for _, num := range numbers {
		total += num
	}
	return total
}

// 7. 클로저 (Closure)
// 함수가 외부 변수를 참조하는 함수를 반환
func makeCounter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

