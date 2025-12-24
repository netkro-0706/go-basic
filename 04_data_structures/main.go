package main

import "fmt"

// 배열, 슬라이스, 맵 학습

func main() {
	fmt.Println("=== Go 데이터 구조 예제 ===\n")

	// 1. 배열 (Array)
	fmt.Println("1. 배열 (Array):")
	var arr1 [5]int // 제로 값으로 초기화
	fmt.Printf("  arr1: %v\n", arr1)
	
	arr2 := [5]int{1, 2, 3, 4, 5}
	fmt.Printf("  arr2: %v\n", arr2)
	
	arr3 := [...]int{10, 20, 30} // 크기 자동 추론
	fmt.Printf("  arr3: %v (크기: %d)\n", arr3, len(arr3))
	fmt.Println()

	// 2. 슬라이스 (Slice) - 배열보다 유연함
	fmt.Println("2. 슬라이스 (Slice):")
	
	// 슬라이스 선언 방법 1: var 키워드
	var slice1 []int
	fmt.Printf("  slice1 (nil): %v, 길이: %d\n", slice1, len(slice1))
	
	// 슬라이스 선언 방법 2: make 함수
	slice2 := make([]int, 3) // 길이 3, 용량 3
	fmt.Printf("  slice2 (make): %v, 길이: %d, 용량: %d\n", slice2, len(slice2), cap(slice2))
	
	// 슬라이스 선언 방법 3: 리터럴
	slice3 := []int{1, 2, 3, 4, 5}
	fmt.Printf("  slice3 (리터럴): %v, 길이: %d, 용량: %d\n", slice3, len(slice3), cap(slice3))
	fmt.Println()

	// 3. 슬라이스 조작
	fmt.Println("3. 슬라이스 조작:")
	
	// 요소 추가 (append)
	slice4 := []int{1, 2, 3}
	fmt.Printf("  초기: %v\n", slice4)
	slice4 = append(slice4, 4, 5, 6)
	fmt.Printf("  append 후: %v\n", slice4)
	
	// 슬라이스 자르기 (slicing)
	slice5 := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	fmt.Printf("  전체: %v\n", slice5)
	fmt.Printf("  [2:5]: %v (인덱스 2부터 5 이전까지)\n", slice5[2:5])
	fmt.Printf("  [:5]: %v (처음부터 5 이전까지)\n", slice5[:5])
	fmt.Printf("  [5:]: %v (인덱스 5부터 끝까지)\n", slice5[5:])
	fmt.Printf("  [:] %v (전체)\n", slice5[:])
	fmt.Println()

	// 4. 맵 (Map)
	fmt.Println("4. 맵 (Map):")
	
	// 맵 선언 방법 1: make 함수
	map1 := make(map[string]int)
	map1["apple"] = 5
	map1["banana"] = 3
	fmt.Printf("  map1: %v\n", map1)
	
	// 맵 선언 방법 2: 리터럴
	map2 := map[string]int{
		"apple":  5,
		"banana": 3,
		"orange": 2,
	}
	fmt.Printf("  map2: %v\n", map2)
	fmt.Println()

	// 5. 맵 조작
	fmt.Println("5. 맵 조작:")
	
	// 값 가져오기
	value := map2["apple"]
	fmt.Printf("  map2[\"apple\"] = %d\n", value)
	
	// 값 존재 여부 확인 (ok idiom)
	value2, exists := map2["grape"]
	if exists {
		fmt.Printf("  map2[\"grape\"] = %d\n", value2)
	} else {
		fmt.Printf("  map2[\"grape\"]는 존재하지 않습니다.\n")
	}
	
	// 값 삭제
	delete(map2, "orange")
	fmt.Printf("  delete 후 map2: %v\n", map2)
	fmt.Println()

	// 6. 2차원 슬라이스
	fmt.Println("6. 2차원 슬라이스:")
	matrix := [][]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}
	for i, row := range matrix {
		fmt.Printf("  row %d: %v\n", i, row)
	}
	fmt.Println()

	// 7. 맵의 맵
	fmt.Println("7. 맵의 맵:")
	students := map[string]map[string]int{
		"김철수": {
			"수학": 90,
			"영어": 85,
		},
		"이영희": {
			"수학": 95,
			"영어": 92,
		},
	}
	for name, scores := range students {
		fmt.Printf("  %s: %v\n", name, scores)
	}
	fmt.Println()

	// 8. 슬라이스와 맵 함께 사용
	fmt.Println("8. 슬라이스와 맵 함께 사용:")
	type Person struct {
		Name string
		Age  int
	}
	
	people := []Person{
		{"김철수", 25},
		{"이영희", 30},
		{"박민수", 28},
	}
	
	ageMap := make(map[string]int)
	for _, person := range people {
		ageMap[person.Name] = person.Age
	}
	fmt.Printf("  나이 맵: %v\n", ageMap)
}

