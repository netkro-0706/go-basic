package main

import (
	"fmt"
	"time"
)

// 고루틴(Goroutine)과 채널(Channel) 학습

func main() {
	fmt.Println("=== Go 고루틴과 채널 예제 ===")
	fmt.Println()

	// 1. 기본 고루틴
	fmt.Println("1. 기본 고루틴:")
	fmt.Println("  메인 함수 시작")
	
	// 고루틴으로 실행 (비동기)
	go printNumbers("A")
	go printNumbers("B")
	
	// 고루틴이 실행될 시간을 주기 위해 잠시 대기
	time.Sleep(2 * time.Second)
	fmt.Println("  메인 함수 종료")
	fmt.Println()

	// 2. 채널 기본 사용법
	fmt.Println("2. 채널 기본 사용법:")
	ch := make(chan string)

	// 고루틴에서 채널로 데이터 전송
	go func() {
		ch <- "Hello"
		ch <- "World"
		close(ch) // 채널 닫기
	}()

	// 채널에서 데이터 수신
	for msg := range ch {
		fmt.Printf("  수신: %s\n", msg)
	}
	fmt.Println()

	// 3. 버퍼링된 채널
	fmt.Println("3. 버퍼링된 채널:")
	bufferedCh := make(chan int, 3) // 버퍼 크기 3

	// 버퍼가 차기 전까지는 블로킹되지 않음
	bufferedCh <- 1
	bufferedCh <- 2
	bufferedCh <- 3
	fmt.Println("  3개의 값을 버퍼링된 채널에 전송 완료")

	// 데이터 수신
	fmt.Printf("  수신: %d\n", <-bufferedCh)
	fmt.Printf("  수신: %d\n", <-bufferedCh)
	fmt.Printf("  수신: %d\n", <-bufferedCh)
	fmt.Println()

	// 4. 채널 방향 지정
	fmt.Println("4. 채널 방향 지정:")
	sendCh := make(chan<- int) // 송신 전용
	receiveCh := make(<-chan int) // 수신 전용

	_ = sendCh
	_ = receiveCh
	fmt.Println("  송신 전용 채널과 수신 전용 채널 선언 완료")
	fmt.Println()

	// 5. select 문 (여러 채널 중 하나 선택)
	fmt.Println("5. select 문:")
	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(1 * time.Second)
		ch1 <- "첫 번째 채널"
	}()

	go func() {
		time.Sleep(500 * time.Millisecond)
		ch2 <- "두 번째 채널"
	}()

	// 먼저 준비된 채널의 값을 수신
	select {
	case msg1 := <-ch1:
		fmt.Printf("  수신: %s\n", msg1)
	case msg2 := <-ch2:
		fmt.Printf("  수신: %s\n", msg2)
	}
	fmt.Println()

	// 6. select with default (non-blocking)
	fmt.Println("6. select with default (논블로킹):")
	ch3 := make(chan string)

	select {
	case msg := <-ch3:
		fmt.Printf("  수신: %s\n", msg)
	default:
		fmt.Println("  채널에 데이터가 없어서 default 실행")
	}

	close(ch3)
	fmt.Println()

	// 7. 동시성 패턴: Worker Pool
	fmt.Println("7. Worker Pool 패턴:")
	jobs := make(chan int, 5)
	results := make(chan int, 5)

	// 3개의 워커 고루틴 시작
	for w := 1; w <= 3; w++ {
		go worker(w, jobs, results)
	}

	// 작업 전송
	for j := 1; j <= 5; j++ {
		jobs <- j
	}
	close(jobs)

	// 결과 수집
	for r := 1; r <= 5; r++ {
		result := <-results
		fmt.Printf("  결과 수신: %d\n", result)
	}
	fmt.Println()

	// 8. 동기화: 채널을 사용한 동기화
	fmt.Println("8. 채널을 사용한 동기화:")
	done := make(chan bool)

	go func() {
		fmt.Println("  고루틴 작업 시작")
		time.Sleep(1 * time.Second)
		fmt.Println("  고루틴 작업 완료")
		done <- true // 완료 신호
	}()

	<-done // 완료 신호 대기
	fmt.Println("  메인 함수가 고루틴 완료를 기다림")
}

// 1. 기본 고루틴 예제
func printNumbers(prefix string) {
	for i := 1; i <= 3; i++ {
		fmt.Printf("  [%s] %d\n", prefix, i)
		time.Sleep(100 * time.Millisecond)
	}
}

// 7. Worker Pool 패턴
func worker(id int, jobs <-chan int, results chan<- int) {
	for j := range jobs {
		fmt.Printf("  워커 %d가 작업 %d 처리 중\n", id, j)
		time.Sleep(500 * time.Millisecond) // 작업 시뮬레이션
		results <- j * 2 // 결과 전송
	}
}

