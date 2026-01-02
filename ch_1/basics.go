package main

import "fmt"

func main() {
	var age int
	age = 25
	name := "Mike"
	var (
		name1 string
		name2 string
	)
	name1 = "Jane"
	name2 = "Michael"
	fmt.Println(name1, name2)

	a, b := 20, 16
	fmt.Printf("Hello %s You are %d years old.\n", name, age)
	fmt.Println(a, b)
}
