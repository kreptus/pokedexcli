package main

import (
	"fmt"
)

func commandExplore(cfg *config, locations []string) error {
	for _, location := range locations {
		url := "https://pokeapi.co/api/v2/location-area/" + location
		data, err := cfg.pokeapiClient.ListPokemons(url)
		if err != nil {
			return err
		}
		for _, encounter := range data.PokemonEncounters {
			fmt.Printf(" - %s\n", encounter.Pokemon.Name)
		}
	}
	return nil
}

