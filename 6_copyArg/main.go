package main

import "fmt"

func main() {
	value := 5
	modifyValue(value)
	fmt.Println(value) // 5 — значение не изменилось
	modifyValue1(&value)
	fmt.Println(value) // 10 — значение изменилось
}

func modifyValue(x int) {
	x = 10
}

func modifyValue1(x *int) {
	*x = 10
}
