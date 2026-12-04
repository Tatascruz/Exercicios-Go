package main

import "fmt"

// Ponteiros: Um ponteiro nada mais é do que uma variável que ao invés
// de armazenar um valor (1, "olá", true...), armazena um end de memória

func main() {
	// Memória -> essa memória tem um endereço -> esse endereço guarda um valor

	i := 1
	fmt.Println("Valor inicial:", i)
	fmt.Println("Endendereço de memória de i: ", &i)

	a := &i // a guarda o endereço de i
	fmt.Println("Endereço guardado em a:", a)
	fmt.Println("Valor naquele endereço (*a):", *a) // * traz o VALOR guardado no endereço
	fmt.Println("Endereço da própria variável a (&a):", &a)
}
