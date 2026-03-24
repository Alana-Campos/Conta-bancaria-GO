package main

import (
	"fmt"
)

type ContaCorrente struct {
	Titular string
	Saldo   float64
}

func (c *ContaCorrente) Depositar(valor float64) string {
	if valor > 0 {
		c.Saldo += valor
		return "Depósito realizado com sucesso!"
	}
	return "Valor de depósito inválido."
}

func (c *ContaCorrente) Sacar(valor float64) string {
	podeSacar := valor > 0 && valor <= c.Saldo
	if podeSacar {
		c.Saldo -= valor
		return "Saque realizado com sucesso!"
	}
	return "Saldo insuficiente ou valor inválido."
}

func main() {
	minhaConta := ContaCorrente{Titular: "Usuário", Saldo: 500.0}

	fmt.Printf("Saldo Inicial de %s: R$ %.2f\n", minhaConta.Titular, minhaConta.Saldo)

	fmt.Println(minhaConta.Depositar(200))
	
	fmt.Println(minhaConta.Sacar(100))

	fmt.Printf("Saldo Atual: R$ %.2f\n", minhaConta.Saldo)
}