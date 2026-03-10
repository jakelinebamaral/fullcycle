package main

import "fmt"

type Endereco struct {
	Logradouro string
	numero     int
	Cidade     string
	Estado     string
}

type Pessoa interface {
	Desativar()
}

type Empresa struct {
	Nome string
}

func (e Empresa) Desativar() {}

type Client struct {
	Nome  string
	Idade int
	Ativo bool
	Endereco
}

func (c Client) Desativar() {
	c.Ativo = false
	fmt.Printf("O client %s foi desativado", c.Nome)
}

func Desativacao(pessoa Pessoa) {
	pessoa.Desativar()
}

func main() {
	jake := Client{
		Nome:  "Jake",
		Idade: 28,
		Ativo: true,
	}

	// jake.Ativo = false

	minhaEmpresa := Empresa{}
	Desativacao(minhaEmpresa)

	fmt.Printf("\nNome %s, Idade %v, Ativo %v", jake.Nome, jake.Idade, jake.Ativo)
}
