package main

import "fmt"

func main() {
	tarefas := []string{"Comprar leite", "Pagar contas", "Estudar Go"}
	tarefas = append(tarefas, "Lavar a louça")

	indice := 1 // posição da tarefa a remover ("Pagar contas")
	tarefas = append(tarefas[:indice], tarefas[indice+1:]...)
	fmt.Println(tarefas)
}
