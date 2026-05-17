package main

import "fmt"

type armament struct {
	material string
}

func (a armament) createArmament(material string) (armament, error) {
	switch material {
	case "copper":
	case "bronze":
	case "iron":
	case "steel":
	case "adamantine":
	default:
		return armament{}, fmt.Errorf("invalid material type")
	}
	return armament{material: material}, nil
}

func (a armament) getPotency() (int, error) {
	var potency int
	switch a.material {
	case "copper":
		potency = 1
	case "bronze":
		potency = 2
	case "iron":
		potency = 3
	case "steel":
		potency = 4
	case "adamantine":
		potency = 5
	default:
		return 0, fmt.Errorf("invalid material type potency unknown")
	}
	return potency, nil
}
