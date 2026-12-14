package main

import (
	"fmt"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func main() {
	card := Article(
		// Attributes go first, children after. It is only a convention:
		// gomponents puts every attribute in the tag and the rest between
		// the tags, no matter the order you pass them in.
		Class("card"),
		H2(Text("Party Hat")),

		// Img is a void element. It has no closing tag, and non-attribute
		// children are ignored.
		Img(
			Src("/static/party-hat.svg"),
			Alt("A striped party hat"),
			Width("320"),
			Height("240"),
		),

		P(Text("A hat for parties. One size fits most.")),
		P(Class("price"), Text("€19.00")),
		Button(Type("button"), Text("Add to cart")),
	)

	fmt.Println(card)
}
