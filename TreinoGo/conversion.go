package main

import (
	"fmt"
	"strconv"
)

func StringToNumber(str string) (int, error) {
	return strconv.Atoi(str)
}

func main() {
	num1, err := StringToNumber("123456")
	if err != nil {
		fmt.Println("Erro:", err)
		return
	}

	num2, err := StringToNumber("15228624")
	if err != nil {
		fmt.Println("Erro:", err)
		return
	}

	num3, err := StringToNumber("65897426")
	if err != nil {
		fmt.Println("Erro:", err)
		return
	}

	fmt.Printf("Número 1: %d\n", num1)
	fmt.Printf("Número 2: %d\n", num2)
	fmt.Printf("Número 3: %d\n", num3)

}
