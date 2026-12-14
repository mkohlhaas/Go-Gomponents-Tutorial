package main

import (
	"errors"
	"net/http"

	. "maragu.dev/gomponents"
)

type app struct {
	store Store
}

func (a *app) home(w http.ResponseWriter, r *http.Request) (Node, error) {
	hats, err := a.store.List(r.Context())
	if err != nil {
		return serverErrorPage(), err
	}
	return page("Hats", "Hats for every occasion.", "/", header(), hatList(hats)), nil
}

// newHat shows the empty form.
func (a *app) newHat(w http.ResponseWriter, r *http.Request) (Node, error) {
	return newHatPage(hatForm{}, nil), nil
}

// createHat handles the POST. On success it redirects; on failure it renders
// the form again with the values and the messages.
func (a *app) createHat(w http.ResponseWriter, r *http.Request) (Node, error) {
	if err := r.ParseForm(); err != nil {
		return serverErrorPage(), err
	}

	form := hatForm{
		Name:        r.PostFormValue("name"),
		Description: r.PostFormValue("description"),
		Price:       r.PostFormValue("price"),
		InStock:     r.PostFormValue("in_stock") != "",
	}

	hat, errs := form.validate()
	if len(errs) > 0 {
		// The page is still rendered; the error only supplies the 422 status.
		return newHatPage(form, errs), validationError{}
	}

	hat, err := a.store.Create(r.Context(), hat)
	if err != nil {
		return serverErrorPage(), err
	}

	// Post/Redirect/Get: the browser ends up on a GET page, so a refresh does
	// not create a second hat.
	http.Redirect(w, r, "/hats/"+hat.ID, http.StatusSeeOther)
	return nil, nil
}

func (a *app) showHat(w http.ResponseWriter, r *http.Request) (Node, error) {
	h, err := a.store.Get(r.Context(), r.PathValue("id"))
	if errors.Is(err, ErrNotFound) {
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

// validationError turns a re-rendered form into a 422 Unprocessable Entity.
type validationError struct{}

func (validationError) Error() string   { return "validation failed" }
func (validationError) StatusCode() int { return http.StatusUnprocessableEntity }
