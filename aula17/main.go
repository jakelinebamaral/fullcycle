package main

type Number interface {
	~int | ~float64
}

type MyNumber int

func Soma[T Number](m map[string]T) T {
	var soma T
	for _, v := range m {
		soma += v
	}
	return soma
}

func Compara[T comparable](a T, b T) bool {
	if a == b {
		return true
	}
	return false
}

func main() {
	m := map[string]int{"Jake": 1000, "Lucas": 1000, "Ian": 2000}
	m2 := map[string]float64{"Jake": 100.0, "Lucas": 1000.5, "Ian": 200.0}

	m3 := map[string]MyNumber{"Jake": 1000, "Lucas": 1000, "Ian": 2000}
	println(Soma(m))
	println(Soma(m2))
	println(Soma(m3))
	println(Compara(10, 3))
}
