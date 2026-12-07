package main

import "fmt"

func saudar(nome string) string {
	return fmt.Sprintf("Olá, %s! Bem-vinda ao Go!", nome)
}

func main() {
	var nomeUsuario = "Maria"
	saudacaoFinal := saudar(nomeUsuario)
	fmt.Println(saudacaoFinal)
}
