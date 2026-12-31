package main

import (
	"strings"
	"bufio"
	"fmt"
	"os"
)

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex  > ")
	
		scanner.Scan()
		text := scanner.Text()

		cleaned := cleanInput(text)
		if len(cleaned) == 0 {
			continue
		}
		
		commandName := cleaned[0]
		
		command, exists := getCommands()[commandName]
		if exists {
			err := command.callback(cfg)
			if err != nil {
				fmt.Println(err)
			}
			continue
		} else {
			fmt.Println("Unknown command")
			continue
		}
	}
}


func cleanInput(text string) []string {
	output := strings.ToLower(text)
	words := strings.Fields(output)
	return words
}

type cliCommand struct {
	name		string
	description 	string
	callback	func(*config) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name: 		"help",
			description: 	"Displays a help message",
			callback: 	commandHelp,
		},
		"map": {
			name: 		"map",
			description: 	"Lists the next page of location areas",
			callback:	callbackMap,
		},
		"mapb": {
                        name:           "mapb",
                        description:    "Lists the previous page of location areas",
                        callback:       callbackMapb,
                },
		"exit": {
			name: 		"exit",
			description: 	"Exit the Pokedex",
			callback: 	commandExit,
		},
	}
}
