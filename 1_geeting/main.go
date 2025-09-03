package main

import "fmt"

func greet() {
	fmt.Println("Hello, Go!")
}

func main() {
	greet() // Вызываем один и тот же код в разных местах
	greet()
}

func divideAndRemainder(dividend, divisor int) (int, int) {
	quot := dividend / divisor
	rem := dividend % divisor
	return quot, rem
}
