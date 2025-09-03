package main

import "fmt"

func main() {
	hello := makeGreeter("Привет")
	bye := makeGreeter("Пока")

	hello("Алексей")
	bye("Алексей")
}

func makeGreeter(prefix string) func(string) {
	return func(name string) {
		fmt.Printf("%s, %s!\n", prefix, name)
	}
}
