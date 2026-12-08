package main

import (
	"strings"
	"bufio"
	"os"
	"fmt"
	"log"
	"github.com/kreptus/pokedexcli/internal/pokeapi"
)

type cliCommand struct {
	name 		string
	description	string
	callback	func(*config, []string) error
}

type config struct {
	Commands 		map[string]cliCommand
	pokeapiClient	pokeapi.Client
	Next			*string		
	Previous		*string
	Pokedex			map[string]pokeapi.Pokemon
}

//var commands map[string]cliCommand


func cleanInput(text string) []string {
	
	return strings.Fields(text)
}

func startRepl(cfg *config) {
	commands := map[string]cliCommand{
		"exit": {
			name: 			"exit",
			description: 	"Exit the Pokedex",
			callback: 		commandExit,
		},	
		"help": {
			name: 			"help",
			description: 	"Displays a help message",
			callback:		commandHelp,
		},
		"map": {
			name:			"map",
			description:	"Displays 20 next Pokedex maps",
			callback:		commandMap,
		},
		"mapb": {
			name: 			"mapb",
			description:	"Displays 20 previous Pokedex maps",
			callback:		commandMapb,
		},
		"explore": {
			name: 			"explore",
			description:	"Displays pokemons in the given area",
			callback:		commandExplore,
		},
		"catch": {
			name: 			"catch",
			description:	"Attempts to catch a pokemon",
			callback:		commandCatch,
		},
		"inspect": {
			name:			"inspect",
			description:	"Shows details of pokemon",
			callback:		commandInspect,
		},
		"pokedex": {
			name: 			"pokedex",
			description:	"Lists all caught pokemons",
			callback:		commandPokedex,
		},
	}
	cfg.Commands = commands
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			break
		}
		words := cleanInput(scanner.Text())
		if len(words) == 0 {
			continue
		}

		command, exists := commands[words[0]]
		if !exists {
			fmt.Println("Unknown command")
			continue
		}
		if err := command.callback(cfg, words[1:]); err != nil {
			fmt.Println("Error:", err)
		}
		
			
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}
