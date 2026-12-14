package main

import (
	"fmt"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func main() {
	hats := []Hat{
		{ID: "party", Name: "Party Hat", PriceCents: 1900, InStock: true},
		{ID: "wizard", Name: "Wizard Hat", PriceCents: 4200, InStock: false},
		{ID: "sun", Name: "Sun Hat", PriceCents: 2500, InStock: true},
	}

	fmt.Println(page(hats))

	// Blocks are plain functions, so they compose. featureCard builds on card
	// and still accepts the caller's attributes.
	fmt.Println(featureCard(
		ID("featured"),
		H2(Text("Party Hat")),
		P(Text("Only €19.00 today.")),
	))
}

func page(hats []Hat) Node {
	return Div(
		Class("page"),
		header(),
		hatList(hats),
	)
}
