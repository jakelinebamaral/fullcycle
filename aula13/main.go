package main

func soma(a, b *int) int {
	*a = 3
	*b = 7
	return *a + *b
}

func main() {
	minhaVar1 := 10
	minhaVar2 := 20
	println(soma(&minhaVar1, &minhaVar2))
	print(minhaVar1, " - ", minhaVar2)
}
