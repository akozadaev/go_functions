package main

import (
	"errors"
	"fmt"
)

func divideAndRemainder(dividend, divisor int) (int, int, error) {
	if divisor == 0 {
		return 0, 0, errors.New("division by zero")
	}
	quot := dividend / divisor
	rem := dividend % divisor
	return quot, rem, nil
}

func main() {
	quot, rem, err := divideAndRemainder(10, 3)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Printf("Частное: %d, Остаток: %d\n", quot, rem)

	// Проверяем ситуацию с делением на ноль
	quot, rem, err = divideAndRemainder(10, 0)
	if err != nil {
		fmt.Println("Error:", err)
	}
}
