package main

import "fmt"

func main() {
	quot, rem := divideAndRemainder2(1, 2)
	fmt.Printf("Частное: %d, Остаток: %d\n", quot, rem)
}

func divideAndRemainder2(dividend, divisor int) (quot, rem int) {
	quot = dividend / divisor
	rem = dividend % divisor
	return // "голый return"
}
