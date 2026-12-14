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

	fmt.Println(page("Hats", "Hats for every occasion.", "/", header(), hatList(hats)))

	// Elements the html package does not know about are still just El.
	fmt.Println("Custom element:", El("hat-badge", Attr("tone", "party"), Text("New")))

	// The name clash in action: DataEl is the <data> element, Data is the
	// data-* attribute.
	fmt.Println("Data element:  ", DataEl(Value("42"), Text("42")))
	fmt.Println("Data attribute:", Div(Data("answer", "42"), Text("The answer")))
}
