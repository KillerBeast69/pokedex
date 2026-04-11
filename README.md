# Go Pokedex CLI

A command-line Pokedex application written in Go. This project operates as a REPL (Read-Eval-Print Loop) and interacts with the [PokeAPI](https://pokeapi.co/) to let you explore the Pokemon world, catch Pokemon, and inspect their stats—all from your terminal.

## Features

- **Interactive REPL Interface:** Custom prompt (`Pokedex > `) that parses user commands and arguments.
- **PokeAPI Integration:** Fetches real-time data about locations, Pokemon encounters, and stats.
- **In-Memory Caching:** Includes a custom, thread-safe caching package (`pokecache`) with a configurable reap loop. This ensures that revisiting locations or fetching the same data is instantaneous and reduces API load.
- **Catch Mechanics:** Uses a randomized mathematical probability based on a Pokemon's base experience to determine if a catch is successful.

## Installation & Setup

1. Clone the repository:
   ```bash
   git clone [https://github.com/KillerBeast69/pokedex.git](https://github.com/KillerBeast69/pokedex.git)
   cd pokedex
   ```

2. Build the project:
   ```bash
   go build
   ```

3. Run the executable:
   ```bash
   ./pokedex
   ```
   *(Alternatively, you can just run `go run .` from the root directory)*

## Commands

Once the application is running, you can use the following commands:

- `help`: Displays a list of all available commands and their descriptions.
- `exit`: Closes the Pokedex and exits the application.
- `map`: Displays the names of the next 20 location areas in the Pokemon world.
- `mapb`: Displays the previous 20 location areas.
- `explore <location_name>`: Lists all the Pokemon that can be found in a specific location area.
  - *Example:* `explore pastoria-city-area`
- `catch <pokemon_name>`: Throws a Pokeball at a Pokemon. The chance of catching it depends on its base experience. If caught, it is added to your personal Pokedex.
  - *Example:* `catch pikachu`
- `inspect <pokemon_name>`: Displays the name, height, weight, stats, and types of a Pokemon. You can only inspect Pokemon you have successfully caught.
  - *Example:* `inspect pidgey`
- `pokedex`: Lists all the Pokemon you have caught during your current session.

## Technologies Used

- **Go (Golang)**
- Standard Libraries: `net/http`, `encoding/json`, `sync`, `time`, `math/rand`, `bufio`
