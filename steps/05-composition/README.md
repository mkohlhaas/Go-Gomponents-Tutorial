# Step 05 — Components and composition

**Goal:** stop writing one-off markup and start building blocks you can reuse
and nest.

## New concepts

- A component is **a function that returns a `Node`**. Nothing else. Props are
  parameters or a small struct.
- **Children passthrough.** A block that should accept arbitrary content takes
  `children ...Node` and forwards them with `Group(children)`:

  ```go
  func card(children ...Node) Node {
      return Article(Class("card"), Group(children))
  }
  ```

- **Groups are transparent.** Attributes the caller passes are rendered on the
  root element, so `card(ID("featured"), …)` puts `id="featured"` on the
  `article`.
- **Blocks build on blocks.** `featureCard` calls `card` and adds a class. The
  caller can still add their own children and attributes.
- **A small block needs no parameters.** If it only decorates an element,
  let callers pass attributes as children; they land in the tag.
- **Naming.** In a real project, exported pages and fragments get descriptive
  names (`HatList`, `NewHatPage`), and building blocks are unexported
  (`card`, `badge`) so they cannot collide with dot-imported element names.
  A function named `Button` would shadow the element of the same name.
- **One known rough edge:** if the caller also passes `Class(...)`, there are
  now two `class` attributes, and browsers keep only the first. Step 06 fixes
  that with `JoinAttrs`.

## Build

`steps/05-composition/` splits into `main.go` (data and the page) and
`components.go` (the blocks): `header`, `card`, `featureCard`, `badge`,
`hatCard`, `hatList`.

## Run

```sh
go run ./steps/05-composition
```

Expected output, wrapped for readability:

```html
<div class="page"><h1>Hat Shop</h1><p class="tagline">Hats for every occasion.</p><section class="hats">…</section></div>
<article class="card" class="card-feature" id="featured"><h2>Party Hat</h2><p>Only €19.00 today.</p></article>
```

Notice `id="featured"` survived the two levels of wrapping. Notice also the two
`class` attributes: that is the rough edge mentioned above, and the reason
step 06 exists. Browsers keep the first one, so `card-feature` would be lost
in a real app.

## Exercises

1. **Mirror.** Write a `panel(children ...Node) Node` that renders a
   `Section(Class("panel"), Group(children))`, and use it for the hat list.
2. **Compose.** Add a `priceTag(cents int) Node` block and use it in
   `hatCard`. Then use it in `featureCard` too.
3. **Break & fix.** Call `featureCard(Class("mt-4"), Text("x"))` and inspect
   the output. You get two `class` attributes. Note it; step 06 shows the fix.

## Pitfalls

- `Group(children)` (the function) spreads a slice; `Group{children}` (the
  literal) would make a slice containing a slice, which is a type error.
- Do not name a block after an element (`Div`, `Card`, `Button`). Dot imports
  make the collision silent-ish and confusing.
- Props by struct is better than ten parameters once a component has more than
  three or four inputs.
- A block should not reach into global state or the request. Pass data in.

## Next

[Step 06 — Classes and the page layout](../06-classes-layout/)
