package main

import "fmt"

func main() {
	var nome string = "Maria"
	var idade int = 30
	var cidade string = "Campinas"
	var gostaDeProgramacao bool = true

	fmt.Printf("Meu nome é %s, tenho %d anos e nasci na cidade de %s.\n", nome, idade, cidade)
	fmt.Println("Gosto de programação?", gostaDeProgramacao)
}
