package main

import (
	"fmt"
)

func main() {
	var arr = [...]int{1, 2, 3}
	slice1 := arr[1:2]
	slice2 := append(slice1, 4, 5)

	fmt.Printf("slice1 value=%v\n", slice1)
	fmt.Printf("slice2 value=%v\n", slice2)
	fmt.Printf("slice1 length=%d\n", len(slice1))
	fmt.Println(cap(slice1))
}
