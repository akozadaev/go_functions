package main

import "fmt"

func main() {
	q, r := divideAndRemainder(10, 3)
	fmt.Println("Частное:", q, "Остаток:", r)
}

func divideAndRemainder(dividend, divisor int) (int, int) {
	quot := dividend / divisor
	rem := dividend % divisor
	return quot, rem
}