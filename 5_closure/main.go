package main

import "fmt"

func main() {
	counter := makeCounter()
	fmt.Println(counter()) // 1
	fmt.Println(counter()) // 2
	fmt.Println(counter()) // 3
}

func makeCounter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}
