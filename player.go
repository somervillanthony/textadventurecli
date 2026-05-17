package main

type player struct {
	health            int
	goldCount         int
	currentExperience int
	experienceToLevel int
	equipment         map[string]armament
	stats             map[string]int
}

type armament struct {
	material string
	potency  int
}
