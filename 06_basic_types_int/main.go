package main

import "fmt"

func main() {
	var age int
	age = 25

	var score int = 100
	level := 5

	fmt.Println("Age:", age)
	fmt.Println("Score:", score)
	fmt.Println("Level:", level)

	// Integer arithmetic
	total := score + level
	fmt.Println("Total:", total)

	// Signed and unsigned integer types
	var smallNumber int8 = 127
	var largeNumber int64 = 9223372036854775807
	var positiveNumber uint = 42

	fmt.Println(smallNumber, largeNumber, positiveNumber)
}