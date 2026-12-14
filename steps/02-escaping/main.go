package main

import (
	"fmt"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func main() {
	// Pretend this came from a user, a database, or an API.
	description := `A hat with a <script>alert("party!")</script> surprise.`

	// Text escapes. This is the default, and the only safe choice for data
	// you did not write yourself.
	fmt.Println("Text (escaped):   ", P(Text(description)))

	// Raw does not escape. It is for markup you wrote: inline SVG, script
	// and style bodies. Here it turns the description into live HTML.
	fmt.Println("Raw (unescaped):  ", P(Raw(description)))

	// Attribute values are escaped too, including quotes and ampersands.
	search := A(
		Href(`/search?q=party "hats" & more`),
		Title(`Party "hats" & more`),
		Text("Search"),
	)
	fmt.Println("Attribute values: ", search)

	// Data and Aria build prefixed attributes for you.
	fmt.Println("Data and ARIA:    ", Article(
		Data("hat-id", "party"),
		Aria("label", "Party hat"),
		Text("Party Hat"),
	))

	// Textf formats first, then escapes the result.
	fmt.Println("Formatted:        ", P(Textf("%d hats, in stock: %v", 3, true)))
}
