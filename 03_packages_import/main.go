package main

// import brings external packages into the file that we are working, where actually we need it 

import (
	"fmt"
	"math"
)

func main()  {

	// packageName.functionName -> call a function from a package

	fmt.Println(math.Sqrt(25), math.Min(5, 10), math.Max(5, 10))
}