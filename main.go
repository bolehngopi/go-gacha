package main

import (
	"fmt"
	"math/rand"
)

// Initialize global variables
var pity = 0
var pityLimit = 10
var inventory = map[string]int{}
var characterPool = GetCharacters() // Load character data from characters.go

func pullGacha() {
	pity++ // Increase the pity counter

	var rarity string

	// Check pity limit if has been reached
	if pity >= pityLimit {
		rarity = "SSR"
		pity = 0 // Reset pity to 0
	} else {
		// Generate a random number from 0 to 99
		randomNumber := rand.Intn(100)

		if randomNumber < 5 {
			rarity = "SSR"
			pity = 0 // Reset pity after receiving an SSR
		} else if randomNumber < 25 {
			rarity = "SR"
		} else {
			rarity = "R"
		}
	}

	// Get the item list for the selected rarity from characterPool
	itemOptions := characterPool[rarity]

	// Choose one random item from the list
	randomIndex := rand.Intn(len(itemOptions))
	obtainedItem := itemOptions[randomIndex]

	// Add the item to the inventory and increase its quantity
	itemLabel := "[" + obtainedItem.Rarity + "] " + obtainedItem.Name
	inventory[itemLabel]++

	// Display the result
	fmt.Println("Obtained:", itemLabel)
}

// Display the inventory contents
func viewInventory() {
	fmt.Println("\n--- INVENTORY ---")

	if len(inventory) == 0 {
		fmt.Println("The inventory is empty.")
		return
	}

	for itemName, quantity := range inventory {
		fmt.Printf("- %s (x%d)\n", itemName, quantity)
	}
}

func main() {
	fmt.Print("Hello World!")
}
