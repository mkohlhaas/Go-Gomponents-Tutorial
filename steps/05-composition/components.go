package main

import (
	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

type Hat struct {
	ID         string
	Name       string
	PriceCents int
	InStock    bool
}

func header() Node {
	return Group{
		H1(Text("Hat Shop")),
		P(Class("tagline"), Text("Hats for every occasion.")),
	}
}

// card is a building block. It takes children and adds its own class, so
// callers can put anything inside without the block knowing what it is.
func card(children ...Node) Node {
	return Article(Class("card"), Group(children))
}

// featureCard builds on card. Anything the caller passes, like ID or Class,
// is forwarded; gomponents renders attributes on the root element, so the ID
// lands on the article.
func featureCard(children ...Node) Node {
	return card(Class("card-feature"), Group(children))
}

func badge(kind, label string) Node {
	classes := "badge"
	if kind != "" {
		classes += " badge-" + kind
	}
	return Span(Class(classes), Text(label))
}

func hatCard(h Hat) Node {
	return card(
		H2(Text(h.Name)),
		If(h.InStock, badge("", "In stock")),
		If(!h.InStock, badge("muted", "Sold out")),
		P(Class("price"), Textf("€%.2f", float64(h.PriceCents)/100)),
		If(h.InStock, Button(Type("button"), Text("Add to cart"))),
	)
}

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
