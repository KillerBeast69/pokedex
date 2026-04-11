package main

import (
	"bufio"
	"fmt"
	"os"
)

type config struct {
	next_location_url     *string
	previous_location_url *string
	caught_pokemon        map[string]Pokemon
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	cfg := &config{
		caught_pokemon: make(map[string]Pokemon),
	}

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		user_input := scanner.Text()
		clean_user_input := cleanInput(user_input)
		if len(clean_user_input) == 0 {
			continue
		}

		commandName := clean_user_input[0]

		args := []string{}
		if len(clean_user_input) > 1 {
			args = clean_user_input[1:]
		}

		available_commands := getCommands()

		command, exists := available_commands[commandName]
		if exists {
			err := command.callback(cfg, args...)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}
