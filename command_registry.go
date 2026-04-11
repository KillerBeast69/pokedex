package main

import (
	"fmt"
	"math/rand"
	"os"
)

type cliCommands struct {
	name        string
	description string
	callback    func(cfg *config, args ...string) error
}

func getCommands() map[string]cliCommands {

	return map[string]cliCommands{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "displays the next 20 location areas in Pokemon world",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "displays the previous 20 location areas in the pokemon world",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "it takes the name of a location and displays a list of all the pokemon located there",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "it takes the name of the pokemon and tries to catch it",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "takes the name of the pokemon and prints the name, height, weight, stats and type(s) of the pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "prints the list of all the pokemon you have",
			callback:    commandPokedex,
		},
	}
}

func commandHelp(cfg *config, args ...string) error {
	fmt.Println("\nWelcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()

	for _, cmd := range getCommands() {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	fmt.Println()
	return nil
}

func commandExit(cfg *config, args ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandMap(cfg *config, args ...string) error {
	url := "https://pokeapi.co/api/v2/location-area/"
	if cfg.next_location_url != nil {
		url = *cfg.next_location_url
	}

	res, err := get_location_area(url)
	if err != nil {
		return err
	}

	cfg.next_location_url = res.Next
	cfg.previous_location_url = res.Previous

	for _, loc := range res.Results {
		fmt.Println(loc.Name)
	}
	return nil
}

func commandMapb(cfg *config, args ...string) error {
	if cfg.previous_location_url == nil {
		fmt.Println("you are on the first page")
		return nil
	}

	res, err := get_location_area(*cfg.previous_location_url)
	if err != nil {
		return err
	}

	cfg.next_location_url = res.Next
	cfg.previous_location_url = res.Previous

	for _, loc := range res.Results {
		fmt.Println(loc.Name)
	}

	return nil
}

func commandExplore(cfg *config, args ...string) error {
	if len(args) != 1 {
		return fmt.Errorf("you must provide a location area name\nexample: explore <area name>")
	}

	area_name := args[0]

	fmt.Printf("exploring %s...\n", area_name)

	url := "https://pokeapi.co/api/v2/location-area/"

	res, err := get_location_area_endpoint(url, area_name)
	if err != nil {
		return err
	}

	fmt.Println("found pokemon")

	for _, encounter := range res.PokemonEncounters {
		fmt.Printf(" - %s\n", encounter.Pokemon.Name)
	}

	return nil
}

func commandCatch(cfg *config, args ...string) error {
	if len(args) != 1 {
		return fmt.Errorf("you must provide a pokemon name\nexample: catch <pokemon name>")
	}

	pokemon_name := args[0]

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon_name)

	res, err := get_pokemon_info(pokemon_name)
	if err != nil {
		return err
	}

	base_exp := res.BaseExperience

	rollout := rand.Float64()
	var prob float64

	switch {
	case base_exp <= 50:
		prob = 1.0
	case base_exp <= 100:
		prob = 0.75
	case base_exp <= 175:
		prob = 0.5
	case base_exp <= 250:
		prob = 0.3
	case base_exp <= 340:
		prob = 0.05
	default:
		prob = 0.01
	}

	if prob >= rollout {
		fmt.Printf("%s was caught!\n", pokemon_name)
		cfg.caught_pokemon[pokemon_name] = res
		fmt.Println("You may now inspect it with the inspect command.")
	} else {
		fmt.Printf("%s escaped\n", pokemon_name)
	}

	return nil
}

func commandInspect(cfg *config, args ...string) error {
	if len(args) != 1 {
		return fmt.Errorf("you must provide a pokemon name\nexample: inspect <pokemon name>")
	}

	pokemon_name := args[0]

	pokemon, exists := cfg.caught_pokemon[pokemon_name]
	if !exists {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)

	fmt.Println("Stats:")
	for _, stat := range pokemon.Stats {
		fmt.Printf("  -%s: %d\n", stat.Stat.Name, stat.BaseStat)
	}

	fmt.Println("Types:")
	for _, type_info := range pokemon.Types {
		fmt.Printf("  -%s\n", type_info.Type.Name)
	}

	return nil
}

func commandPokedex(cfg *config, args ...string) error {
	fmt.Println("Your Pokedex:")
	if len(cfg.caught_pokemon) == 0 {
		fmt.Println("You have not caught any pokemon yet!")
		return nil
	}

	for _, pokemon := range cfg.caught_pokemon {
		fmt.Printf(" - %s\n", pokemon.Name)
	}

	return nil
}
