package main

import (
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

// ExponentialSearch performs a search on a sorted array of Items using exponential search.
// It first finds a suitable range by exponentially increasing the index,
// then applies binary search within that range to locate the target ID.
// Time Complexity: O(log i), where i is the index where target lies or should lie.
func (s *Search) ExponentialSearch(tId int) int {
	sorted := s.sort() // Ensure the array is sorted

	var start, end int

	// Base case: check the very first element
	if sorted[0].ID == tId {
		return start // return 0
	}

	var index = 1

	// Step 1: Exponential range discovery
	// Double the index each time to quickly find a potential range where tId may exist
	for i := index; i <= len(sorted)-1; i += index {
		if sorted[i].ID == tId {
			return i // If found directly at index
		} else if tId < sorted[i].ID || i == len(sorted)-1 {
			// If we've passed the target or reached end, define search window
			start = index / 2
			end = i
			break
		} else {
			index = index * 2 // Exponentially increase the step
		}
	}

	// Safety check: ensure end is within bounds
	if end >= len(sorted) {
		end = len(sorted) - 1
	}

	// Step 2: Binary search within the narrowed range
	for start <= end {
		mid := (start + end) / 2

		if sorted[mid].ID == tId {
			return mid // Target found
		} else if sorted[mid].ID > tId {
			end = mid - 1
		} else {
			start = mid + 1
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