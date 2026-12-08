package main

import (
	"fmt"
)

func commandHelp(cfg *config, _ []string) error {
	text := `Welcome to the Pokedex!
Usage:
`
	for _, command := range cfg.Commands {
		text += "\n" +  command.name + ": " + command.description
	}
	fmt.Println(text)
	return nil
}	
