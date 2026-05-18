package main

import (
	"fmt"
)

func commandExplore(player *mainCharacter, args []string) error {
	locations := getLocations()
	if len(args) == 0 {
		fmt.Println("Explorable Locations:")
		for _, value := range locations {
			fmt.Printf("  - %s\n", value.name)
		}
		return nil
	}

	location, ok := locations[args[0]]
	if ok != true {
		return fmt.Errorf("No encounter found in location\n")
	}
	fmt.Println(location)

	return nil
}
