package main

import (
	"fmt"
)

func main () {
	var city string;
	city = "London";

	var favLang = "Golang" // inferred to string

	// :=

	height := 190
	weight := 110.5

	weight = weight + 25

	deadlift, bench := 190, 100

	fmt.Println(city, favLang, height, weight, deadlift, bench)
}