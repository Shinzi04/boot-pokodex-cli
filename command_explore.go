package main

import "fmt"

func exploreMap(cfg *config, args ...string) error {
	if len(args) != 1 {
		return fmt.Errorf("you must provide a location name")
	}

	mapName := args[0]

	pokemonResponse, err := cfg.pokeApiClient.ListPokemons(mapName)
	if err != nil {
		return err
	}

	fmt.Printf("Exploring %s...\n", mapName)
	for _, pokemon := range pokemonResponse.Encounter {
		fmt.Println("- ", pokemon.Pokemon.Name)
	}

	return nil
}
