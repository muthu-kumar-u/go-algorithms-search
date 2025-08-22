package main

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

// LinearSearch performs a linear search to find the first item with the given ID.
// Time Complexity: O(n)
// Space Complexity: O(1)
func (s *Search) LinearSearch(tId int) *Item {
	for _, i := range *s.Items {
		if i.ID == tId {
			return &i // Return first matching item
		}
	}
	return nil // Not found
}
