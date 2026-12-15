package main

type Item struct {
	Name   string
	Rarity string
}

// GetCharacters returns the complete character pool grouped by rarity
func GetCharacters() map[string][]Item {
	return map[string][]Item{
		"SSR": {
			{Name: "Arthur - Dragon Knight", Rarity: "SSR"},
			{Name: "Lyra - Phoenix Sorceress", Rarity: "SSR"},
		},
		"SR": {
			{Name: "Kael - Silver Archer", Rarity: "SR"},
			{Name: "Elina - Crystal Priestess", Rarity: "SR"},
			{Name: "Garrick - Fortress Guardian", Rarity: "SR"},
		},
		"R": {
			{Name: "Iron Soldier", Rarity: "R"},
			{Name: "Novice Archer", Rarity: "R"},
			{Name: "Woodland Traveler", Rarity: "R"},
			{Name: "Healing Potion", Rarity: "R"},
		},
	}
}
