package main

import "fmt"

// 포인터(Pointer) 학습

func main() {
	fmt.Println("=== Go 포인터 예제 ===\n")

	// 1. 포인터 기본 개념
	fmt.Println("1. 포인터 기본 개념:")
	x := 42
	var p *int = &x // x의 주소를 가져옴
	
	fmt.Printf("  x의 값: %d\n", x)
	fmt.Printf("  x의 주소: %p\n", &x)
	fmt.Printf("  p가 가리키는 주소: %p\n", p)
	fmt.Printf("  p가 가리키는 값: %d\n", *p) // 역참조
	fmt.Println()

	// 2. 포인터를 통한 값 변경
	fmt.Println("2. 포인터를 통한 값 변경:")
	fmt.Printf("  변경 전 x: %d\n", x)
	*p = 100 // 포인터를 통해 값 변경
	fmt.Printf("  *p = 100 실행 후 x: %d\n", x)
	fmt.Println()

	// 3. new 함수를 사용한 포인터 생성
	fmt.Println("3. new 함수 사용:")
	ptr := new(int) // int 타입의 포인터를 생성하고 제로 값(0)으로 초기화
	fmt.Printf("  new(int)로 생성한 값: %d\n", *ptr)
	*ptr = 50
	fmt.Printf("  *ptr = 50 후: %d\n", *ptr)
	fmt.Println()

	// 4. nil 포인터
	fmt.Println("4. nil 포인터:")
	var nilPtr *int
	fmt.Printf("  nilPtr == nil: %t\n", nilPtr == nil)
	
	// nil 포인터를 역참조하면 런타임 패닉 발생 (주석 처리)
	// fmt.Printf("  *nilPtr: %d\n", *nilPtr) // 패닉!
	
	// nil 체크
	if nilPtr != nil {
		fmt.Printf("  *nilPtr: %d\n", *nilPtr)
	} else {
		fmt.Println("  nilPtr는 nil입니다.")
	}
	fmt.Println()

	// 5. 포인터를 함수 매개변수로 전달
	fmt.Println("5. 포인터를 함수 매개변수로 전달:")
	a := 10
	b := 20
	fmt.Printf("  swap 전: a=%d, b=%d\n", a, b)
	swap(&a, &b)
	fmt.Printf("  swap 후: a=%d, b=%d\n", a, b)
	fmt.Println()

	// 6. 구조체 포인터
	fmt.Println("6. 구조체 포인터:")
	type Point struct {
		X, Y int
	}
	
	p1 := Point{X: 1, Y: 2}
	p2 := &Point{X: 3, Y: 4}
	
	fmt.Printf("  p1: %+v\n", p1)
	fmt.Printf("  p2: %+v\n", p2)
	fmt.Printf("  p2.X: %d (자동 역참조)\n", p2.X)
	
	// 포인터를 통한 구조체 필드 수정
	p2.X = 10
	fmt.Printf("  p2.X = 10 후: %+v\n", p2)
	fmt.Println()

	// 7. 함수가 포인터를 반환
	fmt.Println("7. 함수가 포인터를 반환:")
	newPoint := createPoint(100, 200)
	fmt.Printf("  createPoint(100, 200): %+v\n", *newPoint)
	fmt.Println()

	// 8. 포인터의 포인터 (드물게 사용)
	fmt.Println("8. 포인터의 포인터:")
	value := 42
	ptr1 := &value
	ptr2 := &ptr1
	
	fmt.Printf("  value: %d\n", value)
	fmt.Printf("  ptr1이 가리키는 값: %d\n", *ptr1)
	fmt.Printf("  ptr2가 가리키는 값: %d\n", **ptr2)
	
	**ptr2 = 999
	fmt.Printf("  **ptr2 = 999 후 value: %d\n", value)
}

// 포인터를 사용한 값 교환
func swap(x, y *int) {
	temp := *x
	*x = *y
	*y = temp
}

// 포인터를 반환하는 함수
func createPoint(x, y int) *struct {
	X, Y int
} {
	p := &struct {
		X, Y int
	}{X: x, Y: y}
	return p
}

