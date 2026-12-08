package main

import (
	"math/rand"
	"fmt"
	"time"
)

func commandCatch(cfg *config, params []string) error {
	for _, name := range params {

		pokemon, err := cfg.pokeapiClient.GetPokemon(name)
		if err != nil {
			return err
		}
		fmt.Printf("Throwing a Pokeball at %s...\n", name)

		chance := int(100.0 / (100.0 + float32(pokemon.BaseExperience)) * 100.0)
		//fmt.Printf("Chance: %d\n", chance)
		time.Sleep(500 * time.Millisecond)

		if rand.Intn(101) >= chance {
			fmt.Printf("%s escaped!\n", name)
			continue
		}
		fmt.Printf("%s was caught!\n", name)
		cfg.Pokedex[name] = pokemon
	}
	return nil	
}
