package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		user_input := scanner.Text()
		clean_user_input := cleanInput(user_input)
		if len(clean_user_input) == 0 {
			continue
		}

		commandName := clean_user_input[0]

		available_commands := getCommands()

		command, exists := available_commands[commandName]
		if exists {
			err := command.callback()
			if err != nil {
				fmt.Println(err)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}
