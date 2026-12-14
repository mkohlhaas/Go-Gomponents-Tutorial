package main

import (
	"log"
	"net/http"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
	ghttp "maragu.dev/gomponents/http"
)

type app struct {
	hats []Hat
}

func main() {
	a := &app{hats: []Hat{
		{ID: "party", Name: "Party Hat", PriceCents: 1900, InStock: true},
		{ID: "wizard", Name: "Wizard Hat", PriceCents: 4200, InStock: false},
		{ID: "sun", Name: "Sun Hat", PriceCents: 2500, InStock: true},
	}}

	addr := ":8080"
	log.Printf("Hat Shop listening on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, newServer(a)); err != nil {
		log.Fatal(err)
	}
}

func newServer(a *app) http.Handler {
	mux := http.NewServeMux()

	// Adapt turns func(w, r) (Node, error) into an http.HandlerFunc. The node
	// is rendered in both the success and the error case.
	mux.Handle("GET /{$}", ghttp.Adapt(a.home))
	mux.Handle("GET /hats", http.RedirectHandler("/", http.StatusMovedPermanently))
	mux.Handle("GET /hats/new", ghttp.Adapt(a.newHat))
	mux.Handle("GET /hats/{id}", ghttp.Adapt(a.showHat))

	// The catch-all sends our own 404 page instead of net/http's plain text.
	mux.Handle("GET /", ghttp.Adapt(a.notFound))

	return withHTML(mux)
}

// withHTML sets the content type once for every response. Content-Type must
// be set before the handler writes anything.
func withHTML(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		next.ServeHTTP(w, r)
	})
}

func (a *app) home(w http.ResponseWriter, r *http.Request) (Node, error) {
	return page("Hats", "Hats for every occasion.", "/", header(), hatList(a.hats)), nil
}

func (a *app) newHat(w http.ResponseWriter, r *http.Request) (Node, error) {
	return page("Add a hat", "Add a hat to the shop.", "/hats/new",
		H1(Text("Add a hat")),
		P(Text("The form arrives in step 11.")),
	), nil
}

func (a *app) showHat(w http.ResponseWriter, r *http.Request) (Node, error) {
	id := r.PathValue("id")
	for _, h := range a.hats {
		if h.ID == id {
			return page(h.Name, h.Name, "/hats/"+h.ID, hatPage(h)), nil
		}
	}
	return notFoundPage(), notFoundError{}
}

func (a *app) notFound(w http.ResponseWriter, r *http.Request) (Node, error) {
	return notFoundPage(), notFoundError{}
}

// notFoundError carries the status code. Adapt checks for a StatusCode method
// and uses it; any other error becomes a 500.
type notFoundError struct{}

func (notFoundError) Error() string   { return "not found" }
func (notFoundError) StatusCode() int { return http.StatusNotFound }
