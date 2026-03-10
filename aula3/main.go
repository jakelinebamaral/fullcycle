package main

type ID int

var (
	a bool = true
	b int
	c string
	e float64
	f ID = 1
)

func main() {
	d := "string"
	d = "string+1"
	println(a, b, c, e, d, f)
}

func t() {
	println(c)
}
