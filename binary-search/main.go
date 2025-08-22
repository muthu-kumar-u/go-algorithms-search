package main

import (
	"fmt"
)

func main() {
	// Initialize search instance
	s := NewSearch()

	// Add items
	s.AddItem(Item{ID: 3, Name: "Banana"})
	s.AddItem(Item{ID: 1, Name: "Apple"})
	s.AddItem(Item{ID: 5, Name: "Orange"})
	s.AddItem(Item{ID: 2, Name: "Mango"})
	s.AddItem(Item{ID: 4, Name: "Grapes"})

	// Test cases
	testIDs := []int{1, 4, 6, 3, 10}

	fmt.Println("\n---- Binary Search Results ----")
	for _, id := range testIDs {
		result := s.BinarySearch(id)
		if result != nil {
			fmt.Printf("Found ID %d → %s\n", id, result.Name)
		} else {
			fmt.Printf("ID %d not found\n", id)
		}
	}
}
