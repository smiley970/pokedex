package pokeapi

import (
	"fmt"
	"io"
	"net/http"
	"encoding/json"
)

type Pokemon struct {
	Count    int    `json:"count"`
	Next     *string `json:"next"`
	Previous *string    `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func (c Client) ListLocation(pageurl *string) (Pokemon, error){
	url := "https://pokeapi.co/api/v2/location-area/"
	if pageurl != nil {
		url = *pageurl
	}
	if data, ok := c.cache.Get(url); ok {
			result := Pokemon{}
			if err := json.Unmarshal(data, &result); err != nil {
					return Pokemon{}, err
			}
			return result, nil
	}

	res, err := http.Get(url)
	if err != nil {
		return Pokemon{}, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return Pokemon{}, err
	}
	c.cache.Add(url, body)
	if res.StatusCode > 299 {
		return Pokemon{}, fmt.Errorf("not the correct status: %v", res.StatusCode)
	}
	results := Pokemon{}
	if err := json.Unmarshal(body, &results); err != nil {
		return Pokemon{}, err
	}
	return results, nil
}


