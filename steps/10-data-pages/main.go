package main

import (
	"errors"
	"log"
	"net/http"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
	ghttp "maragu.dev/gomponents/http"
)

type app struct {
	store Store
}

func main() {
	a := &app{store: NewMemoryStore()}

	addr := ":8080"
	log.Printf("Hat Shop listening on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, newServer(a)); err != nil {
		log.Fatal(err)
	}
}

func newServer(a *app) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /{$}", ghttp.Adapt(a.home))
	mux.Handle("GET /hats", http.RedirectHandler("/", http.StatusMovedPermanently))
	mux.Handle("GET /hats/new", ghttp.Adapt(a.newHat))
	mux.Handle("GET /hats/{id}", ghttp.Adapt(a.showHat))
	mux.Handle("GET /", ghttp.Adapt(a.notFound))
	return withHTML(mux)
}

func withHTML(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		next.ServeHTTP(w, r)
	})
}

func (a *app) home(w http.ResponseWriter, r *http.Request) (Node, error) {
	hats, err := a.store.List(r.Context())
	if err != nil {
		return serverErrorPage(), err
	}
	return page("Hats", "Hats for every occasion.", "/", header(), hatList(hats)), nil
}

func (a *app) newHat(w http.ResponseWriter, r *http.Request) (Node, error) {
	return page("Add a hat", "Add a hat to the shop.", "/hats/new",
		H1(Text("Add a hat")),
		P(Text("The form arrives in step 11.")),
	), nil
}

func (a *app) showHat(w http.ResponseWriter, r *http.Request) (Node, error) {
	h, err := a.store.Get(r.Context(), r.PathValue("id"))
	if errors.Is(err, ErrNotFound) {
		// The page and the error both travel to Adapt: one for the body,
		// one for the status code.
		return notFoundPage(), notFoundError{}
	}
	if err != nil {
		return serverErrorPage(), err
	}
	return page(h.Name, h.Description, "/hats/"+h.ID, hatPage(h)), nil
}

func (a *app) notFound(w http.ResponseWriter, r *http.Request) (Node, error) {
	return notFoundPage(), notFoundError{}
}

type notFoundError struct{}

func (notFoundError) Error() string   { return "not found" }
func (notFoundError) StatusCode() int { return http.StatusNotFound }
