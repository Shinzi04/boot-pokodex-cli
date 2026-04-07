package main

import (
	"pokedexcli/internal/pokeapi"
	"time"
)

func main() {
	pokeClient := pokeapi.NewClient(5 * time.Second)
	cfg := &config{
		pokeApiClient: pokeClient,
		Pokedex:       map[string]pokeapi.Pokemon{},
	}

	StartRepl(cfg)
}
