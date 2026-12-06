package main

import "fmt"

func main() {
	var a int = 1456
	var b int = 538

	fmt.Println("Soma:", a+b)
	fmt.Println("Subtração:", a-b)
	fmt.Println("Multiplicação:", a*b)
	fmt.Println("Divisão inteira:", a/b)
	fmt.Println("Resto:", a%b)
	fmt.Println("Divisão com decimais:", float64(a)/float64(b))
}
