package main

import (
	"fmt"
)

func commandHelp(cfg *config) error {
	text := `Welcome to the Pokedex!
Usage:

`
	for _, command := range commands {
		text += command.name + ": " + command.description + "\n"
	}
	fmt.Printf(text)
	return nil
}	
