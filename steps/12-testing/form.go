package main

import (
	"math"
	"strconv"
	"strings"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

// hatForm is the raw, string-shaped input from the browser. Keep it separate
// from Hat: form input is untrusted and every field is a string.
type hatForm struct {
	Name        string
	Description string
	Price       string
	InStock     bool
}

type formErrors map[string]string

// validate checks the form and converts it to a Hat. It returns every error,
// not just the first, so the user can fix everything in one pass.
func (f hatForm) validate() (Hat, formErrors) {
	errs := formErrors{}

	name := strings.TrimSpace(f.Name)
	if name == "" {
		errs["name"] = "Name is required."
	} else if len([]rune(name)) > 80 {
		errs["name"] = "Keep the name under 80 characters."
	}

	price, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(f.Price), ",", "."), 64)
	if err != nil {
		errs["price"] = "Enter a price like 19.00."
	} else if price < 0 {
		errs["price"] = "The price cannot be negative."
	}

	description := strings.TrimSpace(f.Description)
	if len([]rune(description)) > 500 {
		errs["description"] = "Keep the description under 500 characters."
	}

	return Hat{
		Name:        name,
		Description: description,
		PriceCents:  int(math.Round(price * 100)),
		InStock:     f.InStock,
	}, errs
}

func newHatPage(f hatForm, errs formErrors) Node {
	return page("Add a hat", "Add a hat to the shop.", "/hats/new",
		H1(Text("Add a hat")),
		If(len(errs) > 0, P(Class("form-error"), Text("Please fix the errors below."))),
		Form(
			Class("form"),
			Method("post"),
			Action("/hats"),

			field("name", "Name", errs["name"],
				Input(Type("text"), ID("name"), Name("name"), Value(f.Name), Required(), MaxLength("80")),
			),
			field("price", "Price (€)", errs["price"],
				Input(Type("number"), ID("price"), Name("price"), Value(f.Price), Step("0.01"), Min("0"), Required()),
			),
			field("description", "Description", errs["description"],
				Textarea(ID("description"), Name("description"), Rows("4"), Text(f.Description)),
			),

			Div(
				Class("field checkbox"),
				Label(
					For("in_stock"),
					Input(Type("checkbox"), ID("in_stock"), Name("in_stock"), If(f.InStock, Checked())),
					Text(" In stock"),
				),
			),

			Div(
				Class("form-actions"),
				Button(Type("submit"), Text("Add hat")),
				A(Href("/"), Text("Cancel")),
			),
		),
	)
}

func field(id, label, errMsg string, input Node) Node {
	return Div(
		Class("field"),
		Label(For(id), Text(label)),
		input,
		If(errMsg != "", P(Class("error"), Text(errMsg))),
	)
}
