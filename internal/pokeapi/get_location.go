package pokeapi

import (
	"fmt"
	"io"
	"net/http"
	"encoding/json"
)

type Location struct {
    Name              string `json:"name"`
    PokemonEncounters []struct {
        Pokemon struct {
            Name string `json:"name"`
        } `json:"pokemon"`
    } `json:"pokemon_encounters"`
}

func (c *Client) Get_location(location_name string) (Location, error) {
	url :=  "https://pokeapi.co/api/v2/location-area/" + location_name
	if data, ok := c.cache.Get(url); ok {
			result := Location{}
			if err := json.Unmarshal(data, &result); err != nil {
					return Location{}, err
			}
			return result, nil
	}

	res, err := http.Get(url)
	if err != nil {
		return Location{}, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return Location{}, err
	}
	c.cache.Add(url, body)
	if res.StatusCode > 299 {
		return Location{}, fmt.Errorf("not the correct status: %v", res.StatusCode)
	}
	results := Location{}
	if err := json.Unmarshal(body, &results); err != nil {
		return Location{}, err
	}
	return results, nil
}


