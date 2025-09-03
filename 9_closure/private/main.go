package main

import "fmt"

func main() {
	counter := NewCounter()
	counter("inc")
	counter("inc")
	fmt.Println(counter("get"))
	counter("reset")
	fmt.Println(counter("get"))
}

func NewCounter() func(string) int {
	count := 0
	return func(op string) int {
		switch op {
		case "inc":
			count++
		case "get":
			return count
		case "reset":
			count = 0
		}
		return count
	}
}
