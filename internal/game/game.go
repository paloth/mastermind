package game

import (
	"fmt"
	"mastermind/internal/user"
	"os"
	"reflect"
)

var difficulty = map[int]int{1: 30, 2: 15, 3: 10, 4: 5}

func Start() {
	for {
		fmt.Println("Welcome to the Mastermind !")
		tryLimit := difficultyMode()

		counter := 1
		toGuess := NewCode()

		for {
			fmt.Printf("Try: %d / %d\n", counter, tryLimit)
			userGuess := user.Guess()

			if reflect.DeepEqual(toGuess.value, userGuess) {
				fmt.Printf("Congratulation, you've cracked the code %v\n", toGuess.value)
				switch {
				case user.PlayAgain():
					break
				default:
					fmt.Println("Thank you for playing. See you soon!")
					os.Exit(0)
				}
			} else {
				toGuess.compare(userGuess)
			}

			counter += 1

			if counter > tryLimit {
				fmt.Printf("You've reached the limit. Game Over !\n")
				switch {
				case user.PlayAgain():
					break
				default:
					fmt.Println("Thank you for playing. See you soon!")
					os.Exit(0)
				}
			}
		}
	}
}

func difficultyMode() int {
	var choice int
	fmt.Println("Chose your difficulty")
	for {
		fmt.Print("[1] Easy | [2] Medium | [3] Hard | [4] Hardcore: ")
		if _, err := fmt.Scan(&choice); err != nil {
			fmt.Print(err)
		}
		if choice >= 1 && choice <= 4 {
			break
		} else {
			fmt.Println("Invalid choice. Must be between 1 - 4")
		}
	}
	return difficulty[choice]
}
