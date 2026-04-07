package main

import (
	"bufio"
	"fmt"
	"os"
	"pokedexcli/internal/pokeapi"
	"strings"
)

type config struct {
	pokeApiClient    pokeapi.Client
	nextLocationsURL *string
	prevLocationURL  *string
	Pokedex          map[string]pokeapi.Pokemon
}

func StartRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()

		words := CleanInput(scanner.Text())
		if len(words) == 0 {
			continue
		}

		commandName := words[0]

		args := []string{}
		if len(commandName) > 1 {
			args = words[1:]
		}

		command, ok := getCommands()[commandName]
		if ok {
			err := command.callback(cfg, args...)
			if err != nil {
				fmt.Println(err)
			}
			continue
		} else {
			fmt.Println("Unknown command")
			continue
		}
	}

}

func CleanInput(text string) []string {
	splitText := strings.Split(strings.ToLower(text), " ")
	return splitText
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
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
			description: "Display list of pokemon map (forward)",
			callback:    commandMapf,
		},
		"mapb": {
			name:        "mapb",
			description: "Display list of pokemon map (backward)",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Exploring pokemon on certain area, usage: explore <area-name>",
			callback:    exploreMap,
		},
		"catch": {
			name:        "catch",
			description: "Catch pokemon",
			callback:    catchPokemon,
		},
		"inspect": {
			name:        "inspect",
			description: "Display caught Pokemon information",
			callback:    inspectPokemon,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Display your Pokedex",
			callback:    displayPokedex,
		},
	}
}
