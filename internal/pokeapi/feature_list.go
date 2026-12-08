package pokeapi

import (
	"encoding/json"
	"fmt"
)

func (c *Client) ListLocations(pageURL *string) (Locations, error) {
	url := "https://pokeapi.co/api/v2/location-area"
	if pageURL != nil {
		url = *pageURL
	}
	return GetStructured[Locations](c, url)
}

func (c *Client) ListPokemons(areaURL string) (Pokemons, error) {
	return GetStructured[Pokemons](c, areaURL)
}

func (c *Client) GetPokemon(pokemon string) (Pokemon, error) {
	url := "https://pokeapi.co/api/v2/pokemon/" + pokemon
	return GetStructured[Pokemon](c, url)
}

func GetStructured[T any](c *Client, url string) (T, error) {
	var resp T
	if url == "" {
		return resp, fmt.Errorf("No url")
	}

	val, ok := c.cache.Get(url)
	if !ok {
		val2, err := c.addFromURL(url)
		if err != nil {
			return resp, err
		}
		val = val2
	}

	if err := json.Unmarshal(val, &resp); err != nil {
		return resp, err
	}
	return resp, nil
}


