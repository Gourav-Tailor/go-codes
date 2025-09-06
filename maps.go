package main

import (
	"fmt"
)

func main() {
	var a = map[string]string{"a": "apple", "b": "ball", "c": "cat"}
	b := map[int]string{1: "gourav", 2: "tailor"}
	var c = make(map[string]string)
	c["apple"] = "a"
	c["ball"] = "b"
	c["cat"] = "c"

	fmt.Println(a)
	fmt.Println(b)
	fmt.Println(c)
}
