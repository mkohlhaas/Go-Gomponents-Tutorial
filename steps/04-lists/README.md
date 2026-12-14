# Step 04 — Lists and groups

**Goal:** turn a slice of data into nodes, and return several nodes at once.

## New concepts

- `Map(slice, func(T) Node) Group` maps data to nodes. It is generic, so it
  works for `[]Hat`, `[]string`, `[]*User`, anything.
- `Group` is a `[]Node` that implements `Node`. It renders its children back to
  back.
- Two ways to build one:

  ```go
  Group{nodeA, nodeB}          // a slice literal
  Group(nodeA, nodeB)          // the function form, mostly for spreading
  ```

- A `Group` can be returned from a component that has more than one root
  element. That is a fragment. gomponents has no separate fragment type.
- `Group` is **transparent**: attributes inside it belong to the surrounding
  element. This becomes important for composition in step 05.
- `Map` has no index. Keep a counter in the closure, or use
  `maragu.dev/gomponents/x/slices` (experimental) later.
- Empty states are just another `If`: `If(len(hats) == 0, P(Text("No hats yet.")))`.

## Build

`steps/04-lists/main.go` renders a hat list from a slice, an empty list, a
numbered list, and a two-node header fragment.

## Run

```sh
go run ./steps/04-lists
```

Expected output, wrapped for readability:

```html
<section class="hats"><h2>All hats</h2><ul class="hat-list"><li><article class="card"><h2>Party Hat</h2><span class="badge">In stock</span></article></li>…</ul></section>
<section class="hats"><h2>All hats</h2><p class="empty">No hats yet. Check back soon.</p></section>
<ol class="hat-list"><li>1. Party Hat</li><li>2. Wizard Hat</li><li>3. Sun Hat</li></ol>
<h1>Hat Shop</h1><p class="tagline">Hats for every occasion.</p>
```

## Exercises

1. **Mirror.** Render a `[]string` of categories as an unordered list with
   `Map`. No `Hat` involved.
2. **Compose.** Add a count to the heading: `Textf("All hats (%d)", len(hats))`.
   Then show a “Clear filters” link only when the list is empty.
3. **Break & fix.** Return `Group{H1(...), P(...)}` from inside a `Div(...)`.
   Confirm both children land inside the `div`. Then wrap the same `Group` in
   `Article(Class("card"))` and confirm the class is on the one `article`, not
   on each child.

## Pitfalls

- `Map` returns a `Group`, not a string. Do not try to concatenate it.
- Sorting belongs before `Map`, not inside it.
- Do not loop with `for` and append to a `[]Node` unless you need imperative
  control. `Map` is shorter and harder to get wrong.

## Next

[Step 05 — Components and composition](../05-composition/)
