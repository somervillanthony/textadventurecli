package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func(player *mainCharacter, args []string) error
}

func startRepl(player *mainCharacter) {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Player > ")
		scanner.Scan()

		inputString := scanner.Text()
		words := cleanInput(inputString)

		if len(words) == 0 {
			fmt.Println("Type `help` if you need help")
			continue
		}

		commands := getCommands()
		command := words[0]
		arguments := words[1:]

		value, ok := commands[command]
		if ok != true {
			fmt.Println("Unknown command")
		} else {
			err := value.callback(player, arguments)
			if err != nil {
				fmt.Println(err)
			}
		}
	}
}

func cleanInput(text string) []string {
	lwrText := strings.ToLower(text)
	return strings.Fields(lwrText)
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exits the program",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a list of all commands and their descriptions",
			callback:    commandHelp,
		},
		"status": {
			name:        "status",
			description: "Displays the player's information",
			callback:    commandStatus,
		},
		"explore": {
			name:        "explore",
			description: "On its own it shows the locations you can explore with a second word it will try to explore in that location",
			callback:    commandExplore,
		},
	}
}
