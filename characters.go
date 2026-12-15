package main

type Item struct {
	Name   string
	Rarity string
}

// GetDaftarKarakter mengembalikan seluruh pool karakter berdasarkan rarity
func GetDaftarKarakter() map[string][]Item {
	return map[string][]Item{
		"SSR": {
			{Name: "Arthur - Ksatria Naga", Rarity: "SSR"},
			{Name: "Lyra - Penyihir Phoenix", Rarity: "SSR"},
		},
		"SR": {
			{Name: "Kael - Pemanah Perak", Rarity: "SR"},
			{Name: "Elina - Pendeta Kristal", Rarity: "SR"},
			{Name: "Garrick - Penjaga Benteng", Rarity: "SR"},
		},
		"R": {
			{Name: "Prajurit Besi", Rarity: "R"},
			{Name: "Pemanah Pemula", Rarity: "R"},
			{Name: "Pengembara Kayu", Rarity: "R"},
			{Name: "Ramuan Penyembuh", Rarity: "R"},
		},
	}
}
