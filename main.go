package main

import (
	"bufio"
	"fmt"
	"os"
)

type config struct {
	next_location_url     *string
	previous_location_url *string
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	cfg := &config{}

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
			err := command.callback(cfg)
			if err != nil {
				fmt.Println("Error: %v\n", err)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}
