package main

import (
	"log"
	"net/http"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func main() {
	hats := []Hat{
		{ID: "party", Name: "Party Hat", PriceCents: 1900, InStock: true},
		{ID: "wizard", Name: "Wizard Hat", PriceCents: 4200, InStock: false},
		{ID: "sun", Name: "Sun Hat", PriceCents: 2500, InStock: true},
	}

	mux := http.NewServeMux()

	// {$} matches only the root path, not every path.
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, page("Hats", "Hats for every occasion.", "/", header(), hatList(hats)))
	})

	mux.HandleFunc("GET /hats/new", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, page("Add a hat", "Add a hat to the shop.", "/hats/new",
			H1(Text("Add a hat")),
			P(Text("The form arrives in step 11.")),
		))
	})

	addr := ":8080"
	log.Printf("Hat Shop listening on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

// render is the whole job of serving a gomponents page: set the content type
// before anything is written, then let the node stream itself to the response.
func render(w http.ResponseWriter, r *http.Request, n Node) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := n.Render(w); err != nil {
		// Part of the response may already be on the wire, so we cannot send
		// a clean 500 here. Log it and let the request end.
		log.Printf("render %s: %v", r.URL.Path, err)
	}
}
