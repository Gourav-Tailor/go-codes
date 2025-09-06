package main

import (
	"fmt"
)

type Person struct {
	name   string
	age    int
	job    string
	salary int
}

func printPerson(pers Person) {
	fmt.Printf("name: %v age: %v job: %v salary: %v", pers.name, pers.age, pers.job, pers.salary)
}
func main() {
	var pers1 Person
	pers1.name = "Gourav Tailor"
	pers1.age = 25
	pers1.job = "Software Engineer"
	pers1.salary = 1000000
	printPerson(pers1)
}
