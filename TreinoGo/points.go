package main

import (
	"fmt"
	"strconv"
	"strings"
)

func Points(games []string) int {
	totalPoints := 0
	for _, game := range games {
		score := strings.Split(game, ":")

		x, _ := strconv.Atoi(score[0])
		y, _ := strconv.Atoi(score[1])

		if x == y {
			totalPoints += 1
		}

		if x > y {
			totalPoints += 3
		}
	}
	return totalPoints

}

func main() {
	games := []string{"5:1", "4:4", "3:1", "0:1", "10:9"}
	result := Points(games)
	fmt.Println("Total de pontos:", result)

}
