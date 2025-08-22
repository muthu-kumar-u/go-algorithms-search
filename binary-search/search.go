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

// BinarySearch performs a classic binary search on a sorted array to find an item by ID.
// Returns a pointer to the matched item if found, otherwise nil.
// Time Complexity: O(log n)
// Space Complexity: O(1)
func (s *Search) BinarySearch(tId int) *Item {
	// Make a copy and sort it by ID
	sorted := s.sort()
	start := 0
	end := len(sorted) - 1

	for start <= end {
		mid := (start + end) / 2
		if sorted[mid].ID == tId {
			res := sorted[mid] // avoid pointer to loop variable
			return &res
		} else if tId < sorted[mid].ID {
			end = mid - 1
		} else {
			start = mid + 1
		}
	}

	return nil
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