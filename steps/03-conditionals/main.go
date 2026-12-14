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
	party := Hat{ID: "party", Name: "Party Hat", PriceCents: 1900, InStock: true}
	wizard := Hat{ID: "wizard", Name: "Wizard Hat", PriceCents: 4200, InStock: false}

	// The same component renders two different cards, depending on the data.
	fmt.Println(hatCard(party, true))
	fmt.Println(hatCard(wizard, true))

	// Iff is the lazy variant: the function only runs when the condition is
	// true, so nil pointers inside it are safe. A nil child is skipped, so
	// the empty slot renders as an empty section.
	fmt.Println(Section(Class("featured-slot"), featuredCard(nil)))
	fmt.Println(Section(Class("featured-slot"), featuredCard(&party)))
}

func hatCard(h Hat, canBuy bool) Node {
	return Article(
		Class("card"),
		H2(Text(h.Name)),

		// Two Ifs with opposite conditions stand in for the IfElse that
		// gomponents deliberately does not have.
		If(h.InStock, Span(Class("badge"), Text("In stock"))),
		If(!h.InStock, Span(Class("badge badge-muted"), Text("Sold out"))),

		priceBadge(h.PriceCents),

		// A nil child is skipped, so this button simply does not exist when
		// the hat is sold out or the visitor cannot buy.
		If(canBuy && h.InStock, Button(Type("button"), Text("Add to cart"))),
	)
}

func priceBadge(cents int) Node {
	switch {
	case cents == 0:
		return Span(Class("badge"), Text("Free"))
	case cents >= 5000:
		return Span(Class("badge"), Text("Premium"))
	default:
		return Span(Class("badge"), Textf("€%.2f", float64(cents)/100))
	}
}

func featuredCard(h *Hat) Node {
	return Iff(h != nil, func() Node {
		return Section(Class("featured"), H3(Textf("Featured: %v", h.Name)))
	})
}
