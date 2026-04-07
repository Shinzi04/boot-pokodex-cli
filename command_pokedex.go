package main

import "fmt"

func displayPokedex(cfg *config, _ ...string) error {
	if len(cfg.Pokedex) == 0 {
		return fmt.Errorf("You have no pokemon in your pokedex")
	}

	fmt.Println("Your Pokedex")
	for pokemonName := range cfg.Pokedex {
		fmt.Printf("\t- %s\n", pokemonName)
	}
	return nil
}
