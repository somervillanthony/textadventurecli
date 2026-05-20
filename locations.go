package main

type locations struct {
	name       string
	encounters []monster
}

func getLocations() map[string]locations {
	return map[string]locations{
		"plains": {
			name:       "plains",
			encounters: []monster{newMonster("rabid dog", 1), newMonster("wolf", 2)},
		},
		"forest": {
			name:       "forest",
			encounters: nil,
		},
		"caves": {
			name:       "caves",
			encounters: nil,
		},
	}
}
