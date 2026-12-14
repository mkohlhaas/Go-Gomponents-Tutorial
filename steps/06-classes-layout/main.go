package main

import (
	"fmt"
)

func main() {
	hats := []Hat{
		{ID: "party", Name: "Party Hat", PriceCents: 1900, InStock: true},
		{ID: "wizard", Name: "Wizard Hat", PriceCents: 4200, InStock: false},
		{ID: "sun", Name: "Sun Hat", PriceCents: 2500, InStock: true},
	}

	fmt.Println(page("Hats", "Hats for every occasion.", "/", hatList(hats)))
}
