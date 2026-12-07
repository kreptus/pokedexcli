package main

import (
	"strings"
	"bufio"
	"os"
	"fmt"
	"log"
)

type cliCommand struct {
	name 		string
	description	string
	callback	func(*config) error
}

type config struct {
	Commands 	map[string]cliCommand
	Next		
	Previous
}

var commands map[string]cliCommand

func init() {
	commands = map[string]cliCommand{
		"exit": {
			name: 		"exit",
			description: 	"Exit the Pokedex",
			callback: 	commandExit,
		},	
		"help": {
			name: 		"help",
			description: 	"Displays a help message",
			callback:	commandHelp,
		},
		"map": {
			name:		"map",
			description:	"Displays",
			callback:
	}
}


func cleanInput(text string) []string {
	
	return strings.Fields(text)
}

func startRepl(cfg *config) {
	cfg.commands = commands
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
		if err := command.callback(cfg); err != nil {
			fmt.Println("Error")
			break
		}
		
			
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}
