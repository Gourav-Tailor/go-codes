package main

import (
	"fmt"
)

var outside_function_declaration bool = false

const PI float32 = 3.14

func main() {

	var string_type string = "Gourav"
	var integer_type int = 12500
	var boolean_type bool = true
	infered_type := "Tailor"
	var without_integer_value int
	var without_string_value string
	var without_boolean_value bool
	var a, b, c, d int = 1, 2, 3, 4
	x, y, z := "A", -1, true
	var (
		p float32 = 100
		q float32 = 1.366
		r float32 = -0.21
	)

	fmt.Println(string_type)
	fmt.Println(integer_type)
	fmt.Println(boolean_type)
	fmt.Println(infered_type)
	fmt.Println(without_integer_value)
	fmt.Println(without_string_value)
	fmt.Println(without_boolean_value)
	fmt.Println(outside_function_declaration)
	fmt.Println(a, b, c, d)
	fmt.Println(x, y, z)
	fmt.Println(p, q, r)
	// fmt.Println("Constant PI has value ", PI)
	fmt.Printf("const value is %v and type is %T", PI, PI)
}
