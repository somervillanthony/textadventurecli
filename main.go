package main

func main() {
	player := mainCharacter{
		currentHealth:     100,
		maxHealth:         100,
		level:             1,
		experienceToLevel: 100,
		stats: map[string]int{
			"strength":  1,
			"endurance": 1,
			"vitality":  1,
		},
	}
	startRepl(&player)
}
