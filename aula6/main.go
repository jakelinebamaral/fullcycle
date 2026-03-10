package main

import "fmt"

func main() {
	arr := []int{10, 20, 30, 40, 50, 60, 70, 80, 90, 100}
	fmt.Printf("len=%d cap=%d %v\n", len(arr), cap(arr), arr)

	arr = append(arr, 110, 120, 130, 140, 150, 110, 120, 130, 140, 150, 160, 140, 150, 160, 160, 140, 150, 160, 150, 160, 160, 140, 150, 160)

	fmt.Printf("len=%d cap=%d %v\n", len(arr), cap(arr), arr)
}
