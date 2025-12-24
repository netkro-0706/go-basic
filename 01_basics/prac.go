package main

import "fmt"

func main(){
	var num = [5]int{1, 2, 3, 4, 5}

	fmt.Println(num)
	for _, value := range num {
		fmt.Printf("%d ", value)
	}
	fmt.Println()

	var number int = 1;
	var str string = "string"
	var float float32 = 3.452

	fmt.Printf("%d %s %f\n", number, str, float)
	print("안녕")

	var add1 = addNum(1, 2)
	println("add1", add1)
}

func print(text string){
	fmt.Printf("%s\n", text)
}

func addNum(num1, num2 int) int{
	return num1 + num2
}

