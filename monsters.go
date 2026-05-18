package main

type monster struct {
	name              string
	level             int
	currentHealth     int
	maxHealth         int
	experienceGranted int
	stats             map[string]int
}

func (m monster) newMonster(name string, level int) {

}
