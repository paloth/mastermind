package game

import (
	"fmt"
	"math/rand/v2"
)

type codeToGuess struct {
	value [5]int
}

func NewCode() *codeToGuess {
	var code [5]int
	for i := 0; i < 5; i++ {
		code[i] = rand.IntN(10)
	}

	return &codeToGuess{
		value: code,
	}
}

func (c *codeToGuess) compare(userGuess [5]int) {
	var good, missed int

	// Set the value to -1 if it is well placed and -2 if it exists but not a the good place
	// Nothing to do if the value is wrong
	for i := range userGuess {
		if userGuess[i] == c.value[i] {
			good += 1
			userGuess[i], c.value[i] = -1, -1
			continue
		}

		for j := range c.value {
			if userGuess[j] == -1 {
				continue
			}

			if c.value[j] == userGuess[i] {
				missed += 1
				userGuess[i], c.value[j] = -2, -2
				break
			}
		}
	}
	fmt.Printf("Good: %d | Missed: %d\n\n", good, missed)
}
