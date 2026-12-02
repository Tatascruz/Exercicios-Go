package main

import "fmt"

func main() {
	var resposta int = 7 // número secreto
	var tentativa int

	fmt.Println("=== Jogo da Adivinhação ===")

	for i := 1; i <= 3; i++ {
		fmt.Printf("Tentativa %d: Adivinha o número (0 a 10): ", i)
		fmt.Scan(&tentativa)

		if tentativa == resposta {
			fmt.Println("Parabéns! Você acertou!")
			break
		} else if i < 3 {
			fmt.Println("Errado. Tente novamente.")
		} else {
			fmt.Println("Fim de jogo! O número era:", resposta)

		}
	}
}
