package main

import "fmt"

func commandStatus(player *mainCharacter, args []string) error {
	fmt.Println("Player Status:")
	fmt.Printf("Level: %d\n", player.level)
	fmt.Printf("Health: %d/%d\n", player.currentHealth, player.maxHealth)
	fmt.Printf("Experience: %d/%d\n", player.currentExperience, player.experienceToLevel)
	fmt.Printf("Gold: %d\n", player.goldCount)
	fmt.Println("Stats:")
	for stat, value := range player.stats {
		fmt.Printf("  - %s: %d\n", stat, value)
	}

	return nil
}
