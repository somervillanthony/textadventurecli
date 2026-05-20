package main

import (
	"fmt"
	"math/rand"
)

func commandExplore(player *mainCharacter, args []string) error {
	locations := getLocations()
	if len(args) == 0 {
		fmt.Println("Explorable Locations:")
		for _, value := range locations {
			fmt.Printf("  - %s\n", value.name)
			for _, monster := range value.encounters {
				fmt.Printf("    - %s: Level %d\n", monster.name, monster.level)
			}
		}
		return nil
	}

	location, ok := locations[args[0]]
	if ok != true || len(location.encounters) == 0 {
		return fmt.Errorf("No encounters found in location\n")
	}

	fmt.Println(location.encounters[rand.Intn(len(location.encounters))])

	return nil
}
