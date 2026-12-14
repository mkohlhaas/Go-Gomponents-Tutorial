# Step 13 — The interactivity seam

**Goal:** make every page return either the full layout or just the content
fragment, so a frontend library (Datastar, htmx, Alpine, etc.) can swap
only the changing part.

## New concepts

- **A fragment is just a component.** There is no special type — you return
  the same `Node` you already have, without the `header()` and the `HTML5`
  wrapper.
- **One predicate decides.** `wantsFragment(r *http.Request) bool` checks
  for common signals:

  ```go
  func wantsFragment(r *http.Request) bool {
      if r.Header.Get("Datastar-Request") != "" { return true }
      if r.URL.Query().Get("fragment") == "1" { return true }
      if r.Header.Get("HX-Request") == "true" { return true }
      return false
  }
  ```

  - `Datastar-Request` — Datastar sends this on every fragment request.
  - `?fragment=1` — manual override, works in curl and browser.
  - `HX-Request` — htmx compatibility.
- **The page function builds the body conditionally.** Every handler
  composes the same way:

  ```go
  body := Group{ hatList(hats) }
  if !wantsFragment(r) {
      body = Group{ header(), hatList(hats) }
  }
  return page(..., body)
  ```

  The `page` function still wraps in `HTML5`, but the body is either the
  fragment or the full page content.
- **On successful POST with fragments, return the new content.** When
  `wantsFragment(r)` is true, `createHat` returns `hatPage(hat)` directly
  instead of redirecting. The client swaps it in; no full navigation.
- **Error pages are fragments too.** Validation errors and 404s return the
  error content without the header when requested as fragments.
- **The layout is unchanged.** `page` still calls `HTML5` with the
  conditional body. No duplication, no separate fragment components.

## Build

`steps/13-fragments/` modifies `main.go` to add `wantsFragment` and thread
it through every handler. `components.go`, `form.go`, `store.go`,
`styles.go`, and `main_test.go` are unchanged.

## Run

```sh
go run ./steps/13-fragments
```

```sh
# Full page (browser)
curl -s http://localhost:8080/ | grep -c '<html'  # 1

# Fragment (Datastar/htmx/anything)
curl -s -H 'Datastar-Request: true' http://localhost:8080/ | grep -c '<html'  # 0
curl -s 'http://localhost:8080/?fragment=1' | head -c 200  # starts with <section class="hats">
```

The fragment response contains only the content (`<section class="hats">...`),
no `<html>`, `<head>`, `<nav>`, or `<footer>`.

## Exercises

1. **Mirror.** Add `wantsFragment` check to `newHat` and `showHat` and
   verify `curl -H 'Datastar-Request: true' /hats/new` returns only the
   form.
2. **Compose.** Add a `partial(title, body)` helper that wraps the fragment
   in a `<template>` tag for non-JS fallbacks, and use it when
   `!wantsFragment(r)` but the request is an AJAX call (check
   `X-Requested-With`).
3. **Break & fix.** Remove the `if !wantsFragment(r)` guard from `home`
   and request the page with `?fragment=1`. The header appears inside the
   fragment, breaking the swap. Restore the guard.

## Pitfalls

- Do not create separate "fragment components." The same component renders
  differently based on the request — that is the whole point.
- `wantsFragment` is the only place that knows about Datastar/htmx. The
  rest of the codebase is framework-agnostic.
- Redirects (`303 See Other`) don't work for fragment requests — the
  browser would try to navigate the fragment. Return the new content
  directly instead (as `createHat` does for fragments).
- The `page` function still renders `<html>` even for fragments. That's
  fine; the fragment is the body content. If you need a strict fragment
  without any wrapper, return the body directly from the handler (as
  `createHat` does for fragments).

## What's next

This tutorial ends here. The Hat Shop is a complete server-rendered Go
application with:

- Pure-Go HTML components (steps 00-07)
- HTTP routing, error pages, and a data layer (steps 08-10)
- Forms, validation, and PRG (step 11)
- Component and integration tests (step 12)
- A clean fragment seam for interactivity (step 13)

To add Datastar-powered interactivity (optimistic UI, real-time updates,
SSE), see the **Datastar tutorial** (separate repo). It starts from this
exact codebase and adds:

1. The `github.com/starfederation/datastar/sdk/go` SDK
2. `wantsFragment` check for `Datastar-Request` (already done!)
3. Signal-based state, actions, and SSE endpoints
4. The `data-on-click`, `data-show`, `data-bind` attributes from
   `gomponents-datastar`

The seam is ready. Happy hacking!
