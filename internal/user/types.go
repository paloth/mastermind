package user

import (
	"fmt"
	"strconv"
)

type input struct {
	code string
}

func NewInput() *input {
	var userInput string
	fmt.Print("\nSubmit your guess: ")
	if _, err := fmt.Scanln(&userInput); err != nil {
		fmt.Println(err)
	}

	return &input{
		code: userInput,
	}
}

func (i *input) validate() bool {
	if len(i.code) == 5 {
		for _, char := range i.code {
			_, err := strconv.Atoi(string(char))
			if err != nil {
				fmt.Printf("%s is not valid!\nYour guess should contains only numbers\n", i.code)
				return false
			}
		}
		return true
	}

	fmt.Printf(
		"%s is not valid!\nYour guess should contains 5 values. Current %d\n",
		i.code,
		len(i.code),
	)

	return false
}
