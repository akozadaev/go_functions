package main

import "fmt"

func add(a int, b int) int {
	return a + b
}

func main() {
	// 1. Объявление переменной типа "функция"
	var f func(int, int) int

	// пока nil
	fmt.Println(f == nil) // true

	// присваиваем функцию
	f = add

	// уже не  nil
	fmt.Println(f == nil) // true
	fmt.Println(f(2, 3))  // 5

	// 2. Объявление и инициализация сразу анонимной функцией
	g := func(msg string) {
		fmt.Println("Message:", msg)
	}
	g("Hello!") // Message: Hello!

	// 3. Именованный тип функции
	type Predicate func(int) bool

	var p Predicate = func(n int) bool {
		return n%2 == 0
	}
	fmt.Println(p(4)) // true
}
