package main 

import (
	"fmt"
	"strings"
)

func main() {
	firstName := "Subham"
	lastName := "Tripathy"

	fullName := firstName + " " + lastName;

	fmt.Println(fullName)

	// some string methods

	fmt.Println(strings.ToLower(fullName)) 
	fmt.Println(strings.ToUpper(fullName)) 
	fmt.Println(strings.Join([]string{firstName, lastName}, "-"))
}