# 🎮 PokédexCLI

> An interactive terminal Pokédex powered by the PokéAPI, built in Go.

![Go](https://img.shields.io/badge/Go-1.26-00ADD8?style=flat&logo=go)
![PokéAPI](https://img.shields.io/badge/PokéAPI-v2-EF5350?style=flat)
![Dependencies](https://img.shields.io/badge/dependencies-none-lightgrey)

---

## Overview

PokédexCLI is an interactive REPL (Read-Eval-Print Loop) that lets you explore the Pokémon world directly from your terminal. Navigate location areas via the PokéAPI with forward/backward pagination, encounter wild Pokémon in specific areas, attempt to catch them using a probability model scaled to their base experience, and inspect your collection. All API responses are stored in an in-memory TTL cache backed by a goroutine-driven reap loop, eliminating redundant network requests within the cache interval.

---

## Key Features

- 🗺️ **World Navigation** — Page through Pokémon location areas with `map` (next 20) and `mapb` (previous 20), tracking pagination cursors in session state
- 🔍 **Area Exploration** — `explore <area-name>` fetches all Pokémon encounters for a given location area and lists them
- ⚾ **Probability-Based Catching** — `catch <pokemon>` fetches the Pokémon's `base_experience` from the API and rolls against a tiered catch-rate table; stronger Pokémon are harder to catch
- 🔬 **Pokémon Inspection** — `inspect <pokemon>` prints name, height, weight, all base stats, and type(s) for any caught Pokémon in your session
- 📖 **Pokédex Listing** — `pokedex` lists the names of all Pokémon currently in your caught collection
- ⚡ **In-Memory TTL Cache** — Thread-safe cache (`sync.RWMutex`) stores raw API response bytes keyed by URL; a background `reapLoop` goroutine removes stale entries on a configurable interval (5 minutes in production)
- 🧪 **Tested Core Logic** — Unit tests cover cache `Add`/`Get` correctness, TTL-based expiry, and REPL input sanitisation (`cleanInput`)

---

## Tech Stack

| Technology | Role |
|---|---|
| Go 1.26 | Primary language |
| PokéAPI v2 (`pokeapi.co`) | Pokémon world data source |
| `net/http` | HTTP client for all API requests |
| `encoding/json` | JSON deserialisation of API responses |
| `sync.RWMutex` | Thread-safe cache access |
| `math/rand` | Catch probability RNG |
| `bufio.Scanner` | REPL input reading |

**No external dependencies are required.**

---

## Installation

**Prerequisites:** Go 1.22+

```bash
# 1. Clone the repository
git clone https://github.com/KillerBeast69/pokedexcli.git
cd pokedexcli

# 2. Build the binary
go build -o pokedex .
```

---

## Usage

```bash
# Start the interactive REPL
./pokedex
```

### Commands

| Command | Arguments | Description |
|---|---|---|
| `help` | — | Display all available commands with descriptions |
| `map` | — | Show the next 20 location areas |
| `mapb` | — | Show the previous 20 location areas |
| `explore` | `<area-name>` | List all Pokémon encounters in a location area |
| `catch` | `<pokemon-name>` | Attempt to catch a Pokémon |
| `inspect` | `<pokemon-name>` | Display stats for a caught Pokémon |
| `pokedex` | — | List all caught Pokémon |
| `exit` | — | Quit the Pokédex |

### Catch Rate Table

Catch probability is derived from a Pokémon's `base_experience` field:

| Base Experience | Catch Rate |
|---|---|
| ≤ 50 | 100% |
| ≤ 100 | 75% |
| ≤ 175 | 50% |
| ≤ 250 | 30% |
| ≤ 340 | 5% |
| > 340 | 1% |

### Example Session

```
Pokedex > map
canalave-city-area
eterna-city-area
pastoria-city-area
...

Pokedex > explore canalave-city-area
exploring canalave-city-area...
found pokemon
 - tentacool
 - tentacruel
 - staryu

Pokedex > catch tentacool
Throwing a Pokeball at tentacool...
tentacool was caught!
You may now inspect it with the inspect command.

Pokedex > inspect tentacool
Name: tentacool
Height: 9
Weight: 455
Stats:
  -hp: 40
  -attack: 40
  -defense: 35
  -special-attack: 50
  -special-defense: 100
  -speed: 70
Types:
  -water
  -poison

Pokedex > pokedex
Your Pokedex:
 - tentacool
```

**Run tests:**
```bash
go test ./...
```

---

## Project Structure

```
pokedexcli/
├── main.go              # Entry point: initialises config, runs the REPL scanner loop
├── repl.go              # cleanInput(): lowercases and tokenises whitespace-delimited input
├── repl_test.go         # Unit tests for cleanInput (empty input, tabs, newlines, casing)
├── command_registry.go  # getCommands() map + all command handler implementations
├── pokeapi.go           # HTTP client, JSON types, cache integration, API helper functions
└── internal/
    └── pokecache/
        ├── pokecache.go       # Cache struct with Add(), Get(), and background reapLoop()
        └── pokecache_test.go  # Tests: cache hit/miss correctness + TTL expiry
```

**Key data flows:**

- `main.go` → reads input → calls `cleanInput` → looks up command in `getCommands()` → invokes callback with `*config` and args
- Command callbacks → call `get_req(url)` → checks `global_cache` → on miss, fetches via `net/http`, caches bytes, returns
- `pokeapi.go` → `get_req` + `unmarshal_data` pattern used by all three API endpoints (location areas, area detail, Pokémon detail)
- Caught Pokémon are stored in `cfg.caught_pokemon map[string]Pokemon` (in-memory; not persisted between sessions)

---

## Contributing

To add a new command, add an entry to the map returned by `getCommands()` in `command_registry.go`. The callback signature must be `func(cfg *config, args ...string) error`. New PokéAPI endpoints should follow the `get_req` + `unmarshal_data` pattern in `pokeapi.go`, with a corresponding response struct using `json` struct tags.

---
