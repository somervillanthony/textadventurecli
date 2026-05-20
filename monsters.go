package main

type monster struct {
	name              string
	level             int
	stats             map[string]int
	currentHealth     int
	maxHealth         int
	experienceGranted int
}

func newMonster(name string, level int) monster {
	newMon := monster{
		name:  name,
		level: level,
		stats: map[string]int{
			"strength":  level + 1,
			"endurance": level + 1,
			"vitality":  level + 1,
		},
		currentHealth:     100,
		maxHealth:         100,
		experienceGranted: 10 + level,
	}
	newMon.maxHealth += 10 + newMon.level
	newMon.currentHealth = newMon.maxHealth
	return newMon
}
