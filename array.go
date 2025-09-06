package main

import (
	"fmt"
)

func main() {
	var arr1 = [4]int{1, 2, 3}
	arr2 := [5]int{1, 2, 3, 4, 5}
	var arr3 = [...]float32{1.22, 2.33, 3.44}
	arr4 := [...]float32{1.1, 2.2, 3.3, 4.4}
	var string_array = [5]string{1: "Gourav", 3: "Tailor"}

	fmt.Println(arr1)
	fmt.Println(arr2)
	fmt.Println(arr3)
	fmt.Println(arr4)
	fmt.Println(arr1[0])
	arr1[0] = 10
	fmt.Println(arr1[0])
	fmt.Println(string_array)
	fmt.Println(len(string_array))
}
