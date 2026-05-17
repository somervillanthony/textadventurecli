package main

type mainCharacter struct {
	currentHealth     int
	maxHealth         int
	goldCount         int
	level             int
	currentExperience int
	experienceToLevel int
	equipment         map[string]armament
	stats             map[string]int
}
