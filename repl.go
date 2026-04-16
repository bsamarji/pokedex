package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/bsamarji/pokedex/internal"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

type config struct {
	BaseLocationURL string
	BasePokemonURL  string
	Next            string
	Previous        string
	Cache           *internal.Cache
	CaughtPokemon   map[string]internal.Pokemon
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

func getCommands() map[string]cliCommand {

	commands := map[string]cliCommand{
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
			description: "Displays a list of location areas",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays a list of previous location areas",
			callback:    commandMapB,
		},
		"explore": {
			name:        "explore",
			description: "Displays a list of pokemon in a named area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Attempts to catch a pokemon and add them to the pokedex",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Displays information for the pokemon, if the pokemon has been caught and added to the pokedex",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Displays the names of all the pokemon in the pokedex",
			callback:    commandPokedex,
		},
	}
	return commands
}

func startRepl() {
	cfg := &config{
		BaseLocationURL: "https://pokeapi.co/api/v2/location-area/",
		BasePokemonURL:  "https://pokeapi.co/api/v2/pokemon/",
		Cache:           internal.NewCache(5),
		CaughtPokemon: make(map[string]internal.Pokemon, 0),
	}
	commands := getCommands()
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")

		scanner.Scan()
		if err := scanner.Err(); err != nil {
			fmt.Fprintln(os.Stderr, "Error reading input:", err)
			continue
		}

		input := scanner.Text()
		cleanedInput := cleanInput(input)
		var commandName string
		if len(cleanedInput) > 0 {
			commandName = cleanedInput[0]
		}

		command, ok := commands[commandName]
		if ok {
			args := []string{}
			if len(cleanedInput) > 1 {
				args = cleanedInput[1:]
			}
			err := command.callback(cfg, args...)
			if err != nil {
				fmt.Fprintln(os.Stderr, "Error executing command:", err)
			}
		} else {
			fmt.Println("Unknown command:", commandName)
		}
	}
}
