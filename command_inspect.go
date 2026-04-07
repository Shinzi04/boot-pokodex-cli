package main

import "fmt"

func inspectPokemon(cfg *config, args ...string) error {
	if len(args) != 1 {
		return fmt.Errorf("you must provide a valid pokemon name!")
	}

	pokemonName := args[0]

	pokemon, ok := cfg.Pokedex[pokemonName]
	if !ok {
		return fmt.Errorf("you have not caught that pokemon")
	}

	fmt.Println("Name: ", pokemon.Name)
	fmt.Println("Height: ", pokemon.Height)
	fmt.Println("Weight: ", pokemon.Weight)
	fmt.Println("Stats: ")
	for _, stat := range pokemon.Stats {
		fmt.Printf("\t-%s: %d\n", stat.Name, stat.Base)
	}
	fmt.Println("Types: ")
	for _, ptype := range pokemon.Types {
		fmt.Printf("\t-%s\n", ptype.Type.Name)
	}

	return nil
}
