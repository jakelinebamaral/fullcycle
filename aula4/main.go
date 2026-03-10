package main

import "fmt"

type ID int

var (
	a bool = true
	b int
	c string
	e float64
	f ID = 1
)

func main() {
	fmt.Printf("O tipo de F é %T", f)
}

func t() {
	println(c)
}
