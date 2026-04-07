package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) CatchPokemon(pokemonName string) (Pokemon, error) {
	pokemonResponse := Pokemon{}

	url := baseURL + "/pokemon/" + pokemonName

	cacheData, ok := c.cache.Get(url)

	if ok {
		if err := json.Unmarshal(cacheData, &pokemonResponse); err != nil {
			return Pokemon{}, err
		}
		return pokemonResponse, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Pokemon{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return Pokemon{}, err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)

	if err != nil {
		return Pokemon{}, err
	}

	if err := json.Unmarshal(data, &pokemonResponse); err != nil {
		return Pokemon{}, err
	}

	c.cache.Add(url, data)
	return pokemonResponse, nil
}
