package main

import (
	"fmt"
)

func update(x *int) {
	*x = *x + 10
}

func main() {
	var x int = 10
	var p *int
	p = &x

	fmt.Println("value of x", x)
	fmt.Println("address of x", p)
	fmt.Println("value of p", *p)

	a := 8
	b := &a

	fmt.Println("value of a", a)
	fmt.Println("address of a", b)
	fmt.Println("value at b", *b)

	t := 20
	fmt.Println("value of t", t)
	update(&t)
	fmt.Println("value of t after update", t)
}
