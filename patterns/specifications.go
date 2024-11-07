package main

type Specification interface {
	IsSatisfied(item *Item) bool
}

type Category string

const (
	office   Category = "Office"
	home     Category = "Home"
	outdoors Category = "Outdoors"
)

type Item struct {
	name string
	cat  Category
}

func Filter(items []Item, spec Specification) []Item {
	filtered := make([]Item, 2)
	for _, item := range items {
		if spec.IsSatisfied(&item) {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

type CatSpesification struct {
	cat Category
}

func (s CatSpesification) IsSatisfied(item *Item) bool {
	return item.cat == s.cat
}
