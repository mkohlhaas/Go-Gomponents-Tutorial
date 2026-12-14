package main

import (
	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/components"
	. "maragu.dev/gomponents/html"
)

func header() Node {
	return Group{
		H1(hatIcon(), Text(" Hat Shop")),
		P(Class("tagline"), Text("Hats for every occasion.")),
	}
}

// hatIcon uses El and Attr because the html package does not have every SVG
// child element. TitleEl is the element; Title is the attribute.
func hatIcon() Node {
	return SVG(
		Attr("viewBox", "0 0 24 24"),
		Attr("width", "24"),
		Attr("height", "24"),
		Attr("aria-hidden", "true"),
		Attr("focusable", "false"),
		TitleEl(Text("Hat")),
		El("path",
			Attr("d", "M12 3 2 9h20L12 3ZM4 11v2h16v-2H4Zm2 4v5h12v-5H6Z"),
			Attr("fill", "currentColor"),
		),
	)
}

// page renders the whole document. This is the one place that knows about
// <html>, <head>, and <body>.
func page(title, description, currentPath string, body ...Node) Node {
	return HTML5(HTML5Props{
		Title:       title + " · Hat Shop",
		Description: description,
		Language:    "en",
		Head: Group{
			// Style is a raw string: Text would escape & and <.
			StyleEl(Raw(css)),
		},
		Body: Group{
			// Attribute nodes in Body are hoisted onto <body>.
			Class("page"),
			nav(currentPath),
			Main(Class("container"), Group(body)),
			footer(),
		},
	})
}

func nav(currentPath string) Node {
	return Nav(
		Class("nav"),
		Div(
			Class("container"),
			A(Href("/"), Class("brand"), Text("🎩 Hat Shop")),
			Div(
				Class("nav-links"),
				navLink("/", "Hats", currentPath),
				navLink("/hats/new", "Add hat", currentPath),
			),
		),
	)
}

func navLink(href, label, currentPath string) Node {
	return A(
		Href(href),
		// Classes renders one class attribute with the true keys, sorted.
		Classes{"nav-link": true, "is-active": currentPath == href},
		Text(label),
	)
}

func footer() Node {
	return Footer(
		Div(Class("container"), Text("Built with gomponents.")),
	)
}

// card now joins its own class with whatever the caller passes, so there is
// exactly one class attribute even when both sides add classes.
func card(children ...Node) Node {
	return Article(JoinAttrs("class", Group(children), Class("card")))
}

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
		// Data renders data-hat-id="…". The name is trusted code, the value
		// is escaped.
		Data("hat-id", h.ID),
		H2(A(Href("/hats/"+h.ID), Text(h.Name))),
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

func hatPage(h Hat) Node {
	return Group{
		P(A(Href("/"), Text("← All hats"))),
		Article(
			Class("card card-detail"),
			Data("hat-id", h.ID),
			H1(Text(h.Name)),
			If(h.InStock, badge("", "In stock")),
			If(!h.InStock, badge("muted", "Sold out")),
			P(Class("price"), Textf("€%.2f", float64(h.PriceCents)/100)),
			P(Text(h.Description)),
			If(h.InStock, Button(Type("button"), Text("Add to cart"))),
		),
	}
}

func errorPage(title, message string) Node {
	return page(title, message, "",
		Div(
			Class("error-page"),
			H1(Text(title)),
			P(Text(message)),
			A(Href("/"), Class("button"), Text("Back to the shop")),
		),
	)
}

func notFoundPage() Node {
	return errorPage("Not found", "We could not find that hat.")
}

func serverErrorPage() Node {
	return errorPage("Something went wrong", "Please try again in a moment.")
}
