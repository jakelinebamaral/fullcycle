package main

import "fmt"

func main() {
	salarios := map[string]int{"Jake": 1000, "Test": 5000}
	fmt.Println(salarios)

	for nome, salario := range salarios {
		fmt.Printf("O salario de %s é %d\n", nome, salario)
	}

	for _, salario := range salarios {
		fmt.Printf("O salario é %v\n", salario)
	}
}
