package main

import (
	"fmt"
)

func familyName(fname string, age int8) {
	fmt.Printf("%v Tailor has age %v \n", fname, age)
}

func calculate(a float32, b float32) (addition float32, substraction float32, division float32, multiplication float32) {
	addition = a + b
	substraction = a - b
	division = a / b
	multiplication = a * b
	return
}

func counter(x int) int {
	if x == 0 {
		return 0
	}
	fmt.Println(x)
	return counter(x - 1)
}

func factorial(x int) (y int) {
	if x > 0 {
		y = x * factorial(x-1)
	} else {
		y = 1
	}
	return
}
func main() {
	familyName("Gourav", 25)
	familyName("Tanu", 23)
	familyName("Jonu", 27)
	a, s, d, m := calculate(2, 4)
	fmt.Println(a, s, d, m)
	counter(10)
	fmt.Println("factorial of 10 is ", factorial(5))
}
