package main

import (
	"time"
	"github.com/kreptus/pokedexcli/internal/pokeapi"
)

func main() {
	pokeClient := pokeapi.NewClient(5 * time.Second, 5 * time.Minute)
	var cfg = config{
		pokeapiClient: pokeClient,
		Pokedex: make(map[string]pokeapi.Pokemon),
	}
	startRepl(&cfg)
}
