package main

import (
	"math"
	"sort"
)

// Item defines a simple structure with ID and Name.
type Item struct {
	ID   int
	Name string
}

// Search wraps a pointer to a slice of Items for search operations.
type Search struct {
	Items *[]Item
}

// NewSearch initializes and returns a new Search instance.
func NewSearch() *Search {
	return &Search{
		Items: &[]Item{},
	}
}

// AddItem appends an item into the search list
func (s *Search) AddItem(item Item) {
	*s.Items = append(*s.Items, item)
}

// JumpSearch performs search in a sorted array using jump search technique.
// It first jumps ahead by sqrt(n) steps to find the block where the target may exist,
// then does a linear scan within that block.
// Time Complexity:
//   - Jump phase: O(√n)
//   - Linear scan: O(√n) worst case
//   - Total: O(√n)
// Space Complexity: O(1)
func (s *Search) JumpSearch(tId int) int {
	sorted := s.sort() // Ensure array is sorted

	// Step size for jump: sqrt of array length
	jump := int(math.Floor(math.Sqrt(float64(len(sorted)))))

	var start, end int

	// Jump phase: find the block where tId may be present
	for i := 0; i < len(sorted); i += jump {
		if sorted[i].ID == tId {
			return i // Direct hit at jump position
		} else if sorted[i].ID >= tId || i == len(sorted)-1 {
			// Found a block that might contain tId
			start = i - jump
			if start < 0 {
				start = 0 // Ensure start doesn't go negative
			}
			end = i
			break
		}
	}

	// Linear search in the block [start, end]
	for i := start; i <= end && i < len(sorted); i++ {
		if sorted[i].ID == tId {
			return i
		}
	}

	// Target not found
	return -1
}


// sort returns a new slice of items sorted by ID
func (s *Search) sort() []Item {
	sorted := make([]Item, len(*s.Items))
	copy(sorted, *s.Items)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].ID < sorted[j].ID
	})
	return sorted
}