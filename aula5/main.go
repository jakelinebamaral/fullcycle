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
	var arr [3]int
	arr[0] = 10
	arr[1] = 20
	arr[2] = 30

	for i, v := range arr {
		fmt.Printf("O valor do indice %d é %d \n", i, v)
	}

}
