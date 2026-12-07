package main

import "fmt"

func main() {
	word := "CodeWars"

	var evenLetters, oddLetters string

	for i := 0; i < len(word); i++ {
		if i%2 == 0 {
			evenLetters += string(word[i])
			continue
		}
		oddLetters += string(word[i])

	}

	fmt.Printf(fmt.Sprintf("%s %s\n", evenLetters, oddLetters))
}
