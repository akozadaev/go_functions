package main

import "fmt"

func main() {
	fib := fibonachchi()
	for i := 0; i < 10; i++ {
		fmt.Print(fib(), " ")
	}
}

func fibonachchi() func() int {
	a, b := 0, 1
	return func() int {
		a, b = b, a+b
		return a
	}
}
