package main

import "sort"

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

// TernerySearch performs a search on a sorted array of Items using ternary search.
// It divides the array into three parts by choosing two mid points,
// and narrows the search window based on where the target might lie.
// Time Complexity: O(log₃ n)
// Use Case: Works well on sorted arrays (especially unimodal functions, though not required here).
func (s *Search) TernerySearch(tId int) int {
	sorted := s.sort() // Ensure the array is sorted

	start, end := 0, len(sorted)-1

	// Loop until the search range is valid
	for start <= end {
		// Calculate the two mid points that divide the range into three parts
		mid1 := start + (end - start) / 3
		mid2 := end - (end - start) / 3

		// Check if either mid point is the target
		if sorted[mid1].ID == tId {
			return mid1
		} else if sorted[mid2].ID == tId {
			return mid2
		}

		// Narrow the search to the middle section
		if tId > sorted[mid1].ID && tId < sorted[mid2].ID {
			start = mid1 + 1
			end = mid2 - 1
		} else if tId < sorted[mid1].ID {
			// Target is in the left third
			end = mid1 - 1
		} else {
			// Target is in the right third
			start = mid2 + 1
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