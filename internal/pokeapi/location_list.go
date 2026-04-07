package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) ListLocations(pageURL *string) (LocationResponse, error) {
	locationResponse := LocationResponse{}
	url := baseURL + "/location-area"
	if pageURL != nil {
		url = *pageURL
	}

	cacheData, ok := c.cache.Get(url)

	if ok {
		if err := json.Unmarshal(cacheData, &locationResponse); err != nil {
			return LocationResponse{}, err
		}
		return locationResponse, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return LocationResponse{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return LocationResponse{}, err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationResponse{}, err
	}

	if err := json.Unmarshal(data, &locationResponse); err != nil {
		return LocationResponse{}, err
	}

	c.cache.Add(url, data)
	return locationResponse, nil
}
