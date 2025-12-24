package main

import "fmt"

// 구조체(Struct)와 메서드(Method) 학습

// 1. 기본 구조체 정의
type Person struct {
	Name string
	Age  int
}

// 2. 구조체 메서드 (Value Receiver)
// 메서드는 구조체의 복사본에 작동
func (p Person) Greet() {
	fmt.Printf("안녕하세요, 제 이름은 %s이고 %d살입니다.\n", p.Name, p.Age)
}

// 3. 구조체 메서드 (Pointer Receiver)
// 메서드는 구조체의 원본을 수정할 수 있음
func (p *Person) HaveBirthday() {
	p.Age++
	fmt.Printf("%s의 생일! 나이가 %d살이 되었습니다.\n", p.Name, p.Age)
}

// 4. 내장 구조체 (Embedded Struct)
type Address struct {
	City    string
	Country string
}

type Employee struct {
	Person  // Person 구조체를 내장
	Address // Address 구조체를 내장
	Salary  float64
}

func main() {
	fmt.Println("=== Go 구조체와 메서드 예제 ===\n")

	// 1. 구조체 생성 방법
	fmt.Println("1. 구조체 생성:")
	
	// 방법 1: 필드명 지정
	p1 := Person{
		Name: "김철수",
		Age:  25,
	}
	fmt.Printf("  p1: %+v\n", p1)
	
	// 방법 2: 순서대로 값 지정
	p2 := Person{"이영희", 30}
	fmt.Printf("  p2: %+v\n", p2)
	
	// 방법 3: 일부 필드만 초기화 (나머지는 제로 값)
	p3 := Person{Name: "박민수"}
	fmt.Printf("  p3: %+v\n", p3)
	fmt.Println()

	// 2. 구조체 필드 접근
	fmt.Println("2. 구조체 필드 접근:")
	fmt.Printf("  p1.Name = %s\n", p1.Name)
	fmt.Printf("  p1.Age = %d\n", p1.Age)
	
	// 포인터를 통한 접근도 자동으로 역참조됨
	p4 := &Person{Name: "최영수", Age: 28}
	fmt.Printf("  p4.Name = %s (포인터를 통한 접근)\n", p4.Name)
	fmt.Println()

	// 3. Value Receiver 메서드 호출
	fmt.Println("3. Value Receiver 메서드:")
	p1.Greet()
	p2.Greet()
	fmt.Println()

	// 4. Pointer Receiver 메서드 호출
	fmt.Println("4. Pointer Receiver 메서드:")
	fmt.Printf("  p1 나이 변경 전: %d\n", p1.Age)
	p1.HaveBirthday()
	fmt.Printf("  p1 나이 변경 후: %d\n", p1.Age)
	fmt.Println()

	// 5. 내장 구조체 (Embedded Struct)
	fmt.Println("5. 내장 구조체:")
	emp := Employee{
		Person: Person{
			Name: "정수진",
			Age:  32,
		},
		Address: Address{
			City:    "서울",
			Country: "한국",
		},
		Salary: 50000,
	}
	fmt.Printf("  emp: %+v\n", emp)
	
	// 내장된 구조체의 필드에 직접 접근 가능
	fmt.Printf("  emp.Name: %s\n", emp.Name)
	fmt.Printf("  emp.City: %s\n", emp.City)
	
	// 내장된 구조체의 메서드도 사용 가능
	emp.Greet()
	fmt.Println()

	// 6. 구조체 포인터
	fmt.Println("6. 구조체 포인터:")
	p5 := &Person{Name: "윤서연", Age: 27}
	fmt.Printf("  p5: %+v\n", p5)
	fmt.Printf("  p5.Name: %s\n", p5.Name) // Go가 자동으로 역참조
	p5.HaveBirthday()
	fmt.Println()

	// 7. 구조체 비교
	fmt.Println("7. 구조체 비교:")
	p6 := Person{Name: "홍길동", Age: 20}
	p7 := Person{Name: "홍길동", Age: 20}
	p8 := Person{Name: "홍길동", Age: 21}
	
	fmt.Printf("  p6 == p7: %t (모든 필드가 같음)\n", p6 == p7)
	fmt.Printf("  p6 == p8: %t (나이가 다름)\n", p6 == p8)
	fmt.Println()

	// 8. 구조체를 함수 매개변수로 전달
	fmt.Println("8. 구조체를 함수 매개변수로 전달:")
	updateAgeByValue(p6)
	fmt.Printf("  Value로 전달 후 p6.Age: %d (변경되지 않음)\n", p6.Age)
	
	updateAgeByPointer(&p6)
	fmt.Printf("  Pointer로 전달 후 p6.Age: %d (변경됨)\n", p6.Age)
}

// Value로 전달 (복사본이 전달됨)
func updateAgeByValue(p Person) {
	p.Age = 100
}

// Pointer로 전달 (원본이 전달됨)
func updateAgeByPointer(p *Person) {
	p.Age = 100
}

