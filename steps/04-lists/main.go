package main

import (
	"fmt"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

type Hat struct {
	ID         string
	Name       string
	PriceCents int
	InStock    bool
}

func main() {
	hats := []Hat{
		{ID: "party", Name: "Party Hat", PriceCents: 1900, InStock: true},
		{ID: "wizard", Name: "Wizard Hat", PriceCents: 4200, InStock: false},
		{ID: "sun", Name: "Sun Hat", PriceCents: 2500, InStock: true},
	}

	fmt.Println(hatList(hats))
	fmt.Println(hatList(nil))
	fmt.Println(numbered(hats))
	fmt.Println(header())
}

// Map turns a slice into a Group, which is just a []Node that renders as one
// node.
func hatList(hats []Hat) Node {
	return Section(
		Class("hats"),
		H2(Text("All hats")),
		If(len(hats) == 0, P(Class("empty"), Text("No hats yet. Check back soon."))),
		If(len(hats) > 0,
			Ul(
				Class("hat-list"),
				Map(hats, func(h Hat) Node {
					return Li(hatCard(h))
				}),
			),
		),
	)
}

func hatCard(h Hat) Node {
	return Article(
		Class("card"),
		H2(Text(h.Name)),
		If(h.InStock, Span(Class("badge"), Text("In stock"))),
		If(!h.InStock, Span(Class("badge badge-muted"), Text("Sold out"))),
	)
}

// Map has no index argument. Keep a counter in the closure when you need one.
func numbered(hats []Hat) Node {
	var index int
	return Ol(
		Class("hat-list"),
		Map(hats, func(h Hat) Node {
			index++
			return Li(Textf("%d. %v", index, h.Name))
		}),
	)
}

// A Group renders several sibling nodes as one. This is how a component
// returns a fragment with more than one root element.
func header() Node {
	return Group{
		H1(Text("Hat Shop")),
		P(Class("tagline"), Text("Hats for every occasion.")),
	}
}
