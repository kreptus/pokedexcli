package main

import (
	"fmt"
)

func commandInspect(cfg *config, params []string) error {
	for _, name := range params {
		pokemon, ok := cfg.Pokedex[name]
		if !ok {
			fmt.Println("you have not caught that pokemon")
			continue
		}

		fmt.Printf(`Name: %s
Height: %d
Weight: %d
Stats:`, pokemon.Name, pokemon.Height, pokemon.Weight)
		for _, stat := range pokemon.Stats {
			fmt.Printf("\n  -%s: %d", stat.Stat.Name, stat.BaseStat)
		}
		fmt.Printf("\nTypes:\n")
		for _, type_ := range pokemon.Types {
			fmt.Printf("  - %s\n", type_.Type.Name)
		}
	}
	return nil
}
