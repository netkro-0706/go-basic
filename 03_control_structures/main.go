package main

import "fmt"

// 조건문과 반복문 학습

func main() {
	fmt.Println("=== Go 제어 구조 예제 ===\n")

	// 1. if-else 문
	fmt.Println("1. if-else 문:")
	checkNumber(10)
	checkNumber(-5)
	checkNumber(0)
	fmt.Println()

	// 2. if문에서 변수 선언 (if with initialization)
	fmt.Println("2. if문에서 변수 선언:")
	if num := 42; num%2 == 0 {
		fmt.Printf("  %d는 짝수입니다.\n", num)
	} else {
		fmt.Printf("  %d는 홀수입니다.\n", num)
	}
	fmt.Println()

	// 3. switch 문 (기본)
	fmt.Println("3. switch 문 (기본):")
	dayOfWeek(1)
	dayOfWeek(5)
	dayOfWeek(7)
	dayOfWeek(8)
	fmt.Println()

	// 4. switch 문 (조건 없음 - if-else 체인 대체)
	fmt.Println("4. switch 문 (조건 없음):")
	checkGrade(95)
	checkGrade(85)
	checkGrade(75)
	checkGrade(65)
	checkGrade(55)
	fmt.Println()

	// 5. switch 문 (타입 확인)
	fmt.Println("5. switch 문 (타입 확인):")
	printType(42)
	printType("Hello")
	printType(3.14)
	printType(true)
	fmt.Println()

	// 6. for 루프 (기본)
	fmt.Println("6. for 루프 (기본):")
	fmt.Print("  1부터 5까지: ")
	for i := 1; i <= 5; i++ {
		fmt.Printf("%d ", i)
	}
	fmt.Println("\n")

	// 7. for 루프 (조건만 - while처럼 사용)
	fmt.Println("7. for 루프 (while처럼):")
	count := 0
	fmt.Print("  count < 3: ")
	for count < 3 {
		fmt.Printf("%d ", count)
		count++
	}
	fmt.Println("\n")

	// 8. 무한 루프
	fmt.Println("8. 무한 루프 (break 사용):")
	i := 0
	for {
		if i >= 3 {
			break
		}
		fmt.Printf("  반복 %d\n", i)
		i++
	}
	fmt.Println()

	// 9. continue 문
	fmt.Println("9. continue 문 (짝수만 출력):")
	fmt.Print("  1-10 중 짝수: ")
	for i := 1; i <= 10; i++ {
		if i%2 != 0 {
			continue
		}
		fmt.Printf("%d ", i)
	}
	fmt.Println("\n")

	// 10. for-range 루프 (컬렉션 순회)
	fmt.Println("10. for-range 루프:")
	
	// 문자열 순회
	str := "Go"
	fmt.Print("  문자열 'Go' 순회: ")
	for index, char := range str {
		fmt.Printf("[%d:%c] ", index, char)
	}
	fmt.Println()
	
	// 배열/슬라이스 순회
	numbers := []int{10, 20, 30}
	fmt.Print("  슬라이스 순회: ")
	for index, value := range numbers {
		fmt.Printf("[%d:%d] ", index, value)
	}
	fmt.Println()
	
	// 인덱스만 필요할 때
	fmt.Print("  인덱스만: ")
	for index := range numbers {
		fmt.Printf("%d ", index)
	}
	fmt.Println()
	
	// 값만 필요할 때
	fmt.Print("  값만: ")
	for _, value := range numbers {
		fmt.Printf("%d ", value)
	}
	fmt.Println()
}

func checkNumber(num int) {
	if num > 0 {
		fmt.Printf("  %d는 양수입니다.\n", num)
	} else if num < 0 {
		fmt.Printf("  %d는 음수입니다.\n", num)
	} else {
		fmt.Printf("  %d는 0입니다.\n", num)
	}
}

func dayOfWeek(day int) {
	switch day {
	case 1:
		fmt.Println("  월요일")
	case 2:
		fmt.Println("  화요일")
	case 3:
		fmt.Println("  수요일")
	case 4:
		fmt.Println("  목요일")
	case 5:
		fmt.Println("  금요일")
	case 6:
		fmt.Println("  토요일")
	case 7:
		fmt.Println("  일요일")
	default:
		fmt.Println("  잘못된 날짜입니다.")
	}
}

func checkGrade(score int) {
	switch {
	case score >= 90:
		fmt.Printf("  점수 %d: A학점\n", score)
	case score >= 80:
		fmt.Printf("  점수 %d: B학점\n", score)
	case score >= 70:
		fmt.Printf("  점수 %d: C학점\n", score)
	case score >= 60:
		fmt.Printf("  점수 %d: D학점\n", score)
	default:
		fmt.Printf("  점수 %d: F학점\n", score)
	}
}

func printType(value interface{}) {
	switch value.(type) {
	case int:
		fmt.Printf("  %v는 int 타입입니다.\n", value)
	case string:
		fmt.Printf("  %v는 string 타입입니다.\n", value)
	case float64:
		fmt.Printf("  %v는 float64 타입입니다.\n", value)
	case bool:
		fmt.Printf("  %v는 bool 타입입니다.\n", value)
	default:
		fmt.Printf("  %v는 알 수 없는 타입입니다.\n", value)
	}
}

