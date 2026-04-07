package main

import (
	"fmt"
	"math/rand"
)

func catchPokemon(cfg *config, args ...string) error {
	if len(args) != 1 {
		return fmt.Errorf("you must provide a valid pokemon name!")
	}

	pokemonName := args[0]
	pokemonResponse, err := cfg.pokeApiClient.CatchPokemon(pokemonName)
	if err != nil {
		return err
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)

	baseCatchRate := 100.0
	catchRate := baseCatchRate / (baseCatchRate + float64(pokemonResponse.BaseExperience))

	if rand.Float64() < catchRate {
		fmt.Printf("%s was caught!\n", pokemonName)
		cfg.Pokedex[pokemonName] = pokemonResponse
	} else {
		fmt.Printf("%s escaped!\n", pokemonName)
	}

	return nil
}
