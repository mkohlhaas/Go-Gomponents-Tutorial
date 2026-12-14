# Step 03 — Conditionals

**Goal:** render different markup for different data, without a template
`{{if}}`.

## New concepts

- `If(cond, node)` returns the node when `cond` is true, and `nil` otherwise.
  **Nil children are skipped**, both between tags and inside the tag.
- `Iff(cond, func() Node)` is the lazy version. The function only runs when
  `cond` is true.
- The difference matters because **Go evaluates arguments before the call**:

  ```go
  If(user != nil, Text(user.Name))   // panics: user.Name is evaluated first
  Iff(user != nil, func() Node { return Text(user.Name) }) // safe
  ```

  Rule of thumb: use `Iff` whenever the node reads through a pointer, indexes
  a slice, or does work worth skipping.
- There is no `IfElse`. Use two `If`s with opposite conditions, or a function
  with a `switch` when a value maps to one of several nodes.
- Conditional attributes work the same way: `If(h.InStock, Disabled())`.
  Boolean attributes like `Disabled()` take no value.
- A `nil` node is not an error. It renders nothing.

## Build

`steps/03-conditionals/main.go` renders an in-stock card, a sold-out card, and
a featured box that may or may not exist. `priceBadge` uses a `switch` because
it returns exactly one of several nodes.

## Run

```sh
go run ./steps/03-conditionals
```

Expected output, wrapped for readability:

```html
<article class="card"><h2>Party Hat</h2><span class="badge">In stock</span><span class="badge">€19.00</span><button type="button">Add to cart</button></article>
<article class="card"><h2>Wizard Hat</h2><span class="badge badge-muted">Sold out</span><span class="badge">€42.00</span></article>
<section class="featured-slot"></section>
<section class="featured-slot"><section class="featured"><h3>Featured: Party Hat</h3></section></section>
```

Note the first slot: `featuredCard(nil)` renders nothing at all, so the
section is empty. Do not `fmt.Println` a nil `Node` itself — that prints
`<nil>`, which is `fmt` doing its thing, not gomponents.

## Exercises

1. **Mirror.** Give the sold-out card a `Disabled()`-like state by rendering
   `Button(Type("button"), Disabled(), Text("Sold out"))` with `If`.
2. **Compose.** Add a `discountBadge(percent int)` that renders nothing at 0%,
   `Span(Class("badge"), Text("10% off"))` for small discounts, and
   `Span(Class("badge badge-hot"), Text("Half price!"))` at 50% or more.
3. **Break & fix.** Replace `Iff` in `featuredCard` with
   `If(h != nil, Text(h.Name))`, call it with `nil`, and read the panic. Then
   restore `Iff`. Explain why the compiler could not catch it.

## Pitfalls

- `If` evaluates its node eagerly. This is the number one gomponents bug.
- Two opposite `If`s are fine for two branches; a chain of five is a sign you
  want a helper function with a `switch`.
- `If` returns `nil`, not an empty node. Passing it to something that expects
  a non-nil node is fine for rendering, but do not call methods on it.

## Next

[Step 04 — Lists and groups](../04-lists/)
