package user

import (
	"fmt"
	"strconv"
	"strings"
)

func Guess() [5]int {
	for {
		input := NewInput()
		if input.validate() {
			var guess [5]int
			for index, char := range input.code {
				guess[index], _ = strconv.Atoi(string(char))
			}
			return guess
		}
	}
}

func PlayAgain() bool {
	var restart string

	fmt.Print("Would you like play again ? [Y/n]: ")
	if _, err := fmt.Scan(&restart); err != nil {
		fmt.Println(err)
	}

	switch {
	case strings.ToLower(restart) != "y" || strings.ToLower(restart) != "Y" || strings.ToLower(restart) != "yes":
		return false
	default:
		return true
	}
}
