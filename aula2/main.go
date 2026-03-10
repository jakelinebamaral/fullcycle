package main

var (
	a bool = true
	b int
	c string
	e float64
)

func main() {
	d := "string"
	d = "string+1"
	println(a, b, c, e, d)
}

func t() {
	println(c)
}
