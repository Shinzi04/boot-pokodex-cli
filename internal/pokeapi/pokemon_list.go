package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) ListPokemons(Location string) (PokemonOnLocationResponse, error) {
	pokemonOnLocationResponse := PokemonOnLocationResponse{}

	url := baseURL + "/location-area/" + Location
	cacheData, ok := c.cache.Get(url)

	if ok {
		if err := json.Unmarshal(cacheData, &pokemonOnLocationResponse); err != nil {
			return PokemonOnLocationResponse{}, nil
		}

		return pokemonOnLocationResponse, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return PokemonOnLocationResponse{}, nil
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return PokemonOnLocationResponse{}, nil
	}

	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return PokemonOnLocationResponse{}, nil
	}

	if err := json.Unmarshal(data, &pokemonOnLocationResponse); err != nil {
		return PokemonOnLocationResponse{}, nil
	}

	c.cache.Add(url, data)
	return pokemonOnLocationResponse, nil
}
