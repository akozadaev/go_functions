package main

import (
	"fmt"
	"sort"
)

func main() {
	// 1. Обычная функция
	fmt.Println(add(2, 3))

	// 2. Анонимная функция
	numbers := []int{5, 2, 9, 1}
	sort.Slice(numbers, func(i, j int) bool {
		return numbers[i] < numbers[j]
	})
	fmt.Println(numbers)

	// 3. Замыкание
	counter := makeCounter()
	fmt.Println(counter(), counter(), counter())

	// 4. Передача по значению и по указателю
	val := 5
	modifyValue(val)
	fmt.Println("По значению:", val)

	modifyValueByPointer(&val)
	fmt.Println("По указателю:", val)
}

func add(a, b int) int {
	return a + b
}

func makeCounter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

func modifyValue(x int) {
	x = 10
}

func modifyValueByPointer(x *int) {
	*x = 10
}
