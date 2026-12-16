package main

import (
	"fmt"
	"math/rand"
	"strings"
)

// Initialize global variables
var coins = 1000   // Starting coins for the player
var pullCost = 100 // Cost of a single pull
var pity = 0
var pityLimit = 10

// Inventory
var inventory = map[string]int{}
var characterPool = GetCharacters() // Load character data from characters.go

func pullGacha() {

	// Check for sufficient coins
	if coins < pullCost {
		fmt.Println("Not enough coins to pull. You need at least", pullCost, "coins.")
		return
	}

	coins -= pullCost // Deduct the cost of the pull
	pity++            // Increase the pity counter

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
	fmt.Printf("Current Coins: %d\n", coins)
}

// Check the value of an item based on its rarity
func valueOfItem(itemName string) int {
	// Define the value of items based on their rarity
	if strings.HasPrefix(itemName, "[SSR]") {
		return 500
	} else if strings.HasPrefix(itemName, "[SR]") {
		return 150
	}
	return 50
}

// Sold item from the inventory and add coins to the player's balance
func sellItem() {
	fmt.Println("\n--- SELLING ITEM ---")

	if len(inventory) == 0 {
		fmt.Println("The inventory is empty. No items to sell.")
		return
	}

	var itemList []string
	num := 1

	for name, quantity := range inventory {
		value := valueOfItem(name)
		fmt.Printf("%d. %s (x%d) - Value: %d coins each\n", num, name, quantity, value)
		itemList = append(itemList, name)
		num++
	}
	fmt.Println("0. Cancel")

	// Pick an item to sell
	var pickNum int
	fmt.Print("Pick an item to sell (enter the number): ")
	fmt.Scanln(&pickNum)

	if pickNum == 0 {
		fmt.Println("Cancelled selling.")
		return
	}
	if pickNum < 1 || pickNum > len(itemList) {
		fmt.Println("Invalid selection. Please choose a valid item number.")
		return
	}

	selectedItem := itemList[pickNum-1]
	availableQuantity := inventory[selectedItem]
	value := valueOfItem(selectedItem)
	soldQuantity := 1 // Default to selling 1 item

	if availableQuantity > 1 {
		fmt.Printf("You have %d of %s. How many would you like to sell? (1-%d): ", availableQuantity, selectedItem, availableQuantity)
		fmt.Scanln(&soldQuantity)

		if soldQuantity < 1 || soldQuantity > availableQuantity {
			fmt.Printf("Invalid quantity. You only have %d of %s.\n", availableQuantity, selectedItem)
			return
		}
	}

	// Update inventory and coins
	inventory[selectedItem] -= soldQuantity
	coins += value * soldQuantity

	if inventory[selectedItem] <= 0 {
		delete(inventory, selectedItem) // Remove item from inventory if quantity is 0
	}

	fmt.Printf("Sold %dx %s for %d coins. New balance: %d coins.\n", soldQuantity, selectedItem, value*soldQuantity, coins)
}

// Display the inventory contents
func viewInventory() {
	fmt.Println("\n--- INVENTORY ---")
	fmt.Printf("Current Coins: %d\n", coins)

	if len(inventory) == 0 {
		fmt.Println("The inventory is empty.")
		return
	}

	for itemName, quantity := range inventory {
		fmt.Printf("- %s (x%d) (Value: %d coins)\n", itemName, quantity, valueOfItem(itemName))
	}
}

func main() {
	var choice int

	for {
		fmt.Printf("\n=== Gacha Game (Pity: %d/%d) ===\n", pity, pityLimit)
		fmt.Println("1. Pull 1x")
		fmt.Println("2. Pull 10x")
		fmt.Println("3. View Inventory")
		fmt.Println("4. Sell Item")
		fmt.Println("5. Exit")
		fmt.Print("Choose an option (1-5): ")
		fmt.Scanln(&choice)

		if choice == 1 {
			pullGacha()
		} else if choice == 2 {
			fmt.Println("\n--- 10x Pull Results ---")
			for i := 1; i <= 10; i++ {
				fmt.Print(i, ". ")
				pullGacha()
			}
		} else if choice == 3 {
			viewInventory()
		} else if choice == 4 {
			sellItem()
		} else if choice == 5 {
			fmt.Println("Thanks for playing!")
			break
		} else {
			fmt.Println("Invalid choice. Please enter a number from 1 to 5.")
		}
	}
}
