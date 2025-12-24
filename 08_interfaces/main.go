package main

import (
	"fmt"
	"math"
)

// 인터페이스(Interface) 학습

// 1. 기본 인터페이스 정의
// Shape 인터페이스는 Area() 메서드를 가진 모든 타입을 나타냄
type Shape interface {
	Area() float64
	Perimeter() float64
}

// 2. Circle 구조체
type Circle struct {
	Radius float64
}

// Circle이 Shape 인터페이스를 구현
func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

// 3. Rectangle 구조체
type Rectangle struct {
	Width  float64
	Height float64
}

// Rectangle이 Shape 인터페이스를 구현
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// 4. 인터페이스를 매개변수로 받는 함수
func printShapeInfo(s Shape) {
	fmt.Printf("  면적: %.2f, 둘레: %.2f\n", s.Area(), s.Perimeter())
}

func main() {
	fmt.Println("=== Go 인터페이스 예제 ===")
	fmt.Println()

	// 1. 인터페이스 구현 확인
	fmt.Println("1. 인터페이스 구현:")
	circle := Circle{Radius: 5}
	rectangle := Rectangle{Width: 4, Height: 6}

	fmt.Println("  Circle:")
	printShapeInfo(circle)

	fmt.Println("  Rectangle:")
	printShapeInfo(rectangle)
	fmt.Println()

	// 2. 인터페이스 타입 변수
	fmt.Println("2. 인터페이스 타입 변수:")
	var shape Shape
	shape = Circle{Radius: 3}
	fmt.Printf("  shape (Circle): 면적=%.2f\n", shape.Area())

	shape = Rectangle{Width: 2, Height: 3}
	fmt.Printf("  shape (Rectangle): 면적=%.2f\n", shape.Area())
	fmt.Println()

	// 3. 타입 단언 (Type Assertion)
	fmt.Println("3. 타입 단언:")
	shape = Circle{Radius: 10}
	
	// 타입 단언 방법 1: 단일 값 (실패 시 패닉)
	circle2 := shape.(Circle)
	fmt.Printf("  circle2.Radius: %.2f\n", circle2.Radius)

	// 타입 단언 방법 2: 두 개의 값 (실패 시 ok=false)
	if circle3, ok := shape.(Circle); ok {
		fmt.Printf("  타입 단언 성공: circle3.Radius=%.2f\n", circle3.Radius)
	} else {
		fmt.Println("  타입 단언 실패")
	}

	if rect, ok := shape.(Rectangle); ok {
		fmt.Printf("  타입 단언 성공: rect.Width=%.2f\n", rect.Width)
	} else {
		fmt.Println("  타입 단언 실패 (Circle이므로 Rectangle로 변환 불가)")
	}
	fmt.Println()

	// 4. 타입 스위치 (Type Switch)
	fmt.Println("4. 타입 스위치:")
	shapes := []Shape{
		Circle{Radius: 2},
		Rectangle{Width: 3, Height: 4},
		Circle{Radius: 1},
	}

	for i, s := range shapes {
		fmt.Printf("  shapes[%d]: ", i)
		switch v := s.(type) {
		case Circle:
			fmt.Printf("Circle (반지름=%.2f)\n", v.Radius)
		case Rectangle:
			fmt.Printf("Rectangle (가로=%.2f, 세로=%.2f)\n", v.Width, v.Height)
		default:
			fmt.Printf("알 수 없는 타입\n")
		}
	}
	fmt.Println()

	// 5. 빈 인터페이스 (interface{})
	fmt.Println("5. 빈 인터페이스:")
	var emptyInterface interface{}
	emptyInterface = 42
	fmt.Printf("  emptyInterface = 42: %v (타입: %T)\n", emptyInterface, emptyInterface)

	emptyInterface = "Hello"
	fmt.Printf("  emptyInterface = \"Hello\": %v (타입: %T)\n", emptyInterface, emptyInterface)

	emptyInterface = Circle{Radius: 5}
	fmt.Printf("  emptyInterface = Circle: %v (타입: %T)\n", emptyInterface, emptyInterface)
	fmt.Println()

	// 6. 인터페이스 조합
	fmt.Println("6. 인터페이스 조합:")
	type ReadWriter interface {
		Reader
		Writer
	}

	type Reader interface {
		Read() string
	}

	type Writer interface {
		Write(string)
	}

	// 실제 구현은 생략 (예제용)
	fmt.Println("  인터페이스를 조합하여 더 큰 인터페이스를 만들 수 있습니다.")
}

