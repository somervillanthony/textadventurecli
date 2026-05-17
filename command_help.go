package main

import "fmt"

func commandHelp(player *mainCharacter, args []string) error {
	fmt.Println("Listing all commands:")
	fmt.Println()
	commands := getCommands()
	for _, value := range commands {
		fmt.Printf("%s: %s\n", value.name, value.description)
	}
	fmt.Println()
	return nil
}
