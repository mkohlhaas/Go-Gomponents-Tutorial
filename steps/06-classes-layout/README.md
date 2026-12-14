# Step 06 — Classes and the page layout

**Goal:** build the document shell once, and manage conditional and merged
classes without string gymnastics.

## New concepts

- `Classes` is a `map[string]bool` that renders as **one** `class` attribute
  with the true keys, sorted:

  ```go
  Classes{"nav-link": true, "is-active": currentPath == href}
  ```

  It works anywhere `Class` does.
- `JoinAttrs(name, children...)` merges every attribute with that name among
  the direct children into one attribute. It looks through groups at any depth,
  which is exactly what compositional blocks need:

  ```go
  func card(children ...Node) Node {
      return Article(JoinAttrs("class", Group(children), Class("card")))
  }
  ```

  The caller's class, the block's class, and any wrapper's class become a
  single attribute.
- **Two `Class` calls make two attributes**, and the browser keeps only the
  first. `JoinAttrs` is the fix; `Classes` is the fix when you own both sides.
- `components.HTML5(HTML5Props{...})` renders the doctype, `<html>`, `<head>`
  with charset, viewport, title, description, and the `<body>`. `Title` is
  always set; `Description` and `Language` are omitted when empty.
- Attribute nodes inside `Head` or `Body` are **hoisted onto that element**.
  That is how `Class("page")` ends up on `<body>`.
- CSS rides along as a Go constant and is rendered with `StyleEl(Raw(css))`.
  Step 02 already explained why `Text` would be wrong here.

## Build

`steps/06-classes-layout/` adds `styles.go` and rewrites `components.go`
around `page`, `nav`, `navLink`, `footer`, and the `JoinAttrs`-based `card`.
`main.go` renders the whole document.

## Run

```sh
go run ./steps/06-classes-layout
```

Expected output, wrapped and abbreviated:

```html
<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>Hats · Hat Shop</title>
    <meta name="description" content="Hats for every occasion.">
    <style>…</style>
  </head>
  <body class="page">
    <nav class="nav">…<a href="/" class="is-active nav-link">Hats</a>…</nav>
    <main class="container">…</main>
    <footer>…</footer>
  </body>
</html>
```

## Exercises

1. **Mirror.** Render the same page with `currentPath` set to `"/hats/new"`.
   Confirm the active class moves.
2. **Compose.** Make `featureCard` add two classes (`card-feature` and
   `card-wide`) and call it with `Class("mt-4")`. Check that one merged `class`
   attribute comes out.
3. **Break & fix.** Replace `JoinAttrs` in `card` with a plain
   `Article(Class("card"), Group(children))`, pass `Class("mt-4")` to
   `featureCard`, and inspect the duplicate `class` attributes. Restore
   `JoinAttrs`.

## Pitfalls

- `Classes` sorts keys, so do not rely on source order for CSS specificity.
- `JoinAttrs` only sees direct attributes, not attributes inside a child
  element. That is intentional: the caller's class belongs to the block's
  root, not to every nested element.
- Set `Language` explicitly; an empty value omits the attribute.
- The `<style>` element is fine for a tutorial, but a real app usually serves
  a CSS file. The layout is the same either way.

## Next

[Step 07 — Filling gaps, names, debugging](../07-gaps/)
