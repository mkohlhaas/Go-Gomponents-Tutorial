# Step 00 — Hello, hats

**Goal:** get the module running and meet the one type everything is built on.

## New concepts

- `Node` is an interface with a single method:

  ```go
  type Node interface {
      Render(w io.Writer) error
  }
  ```

- Elements, attributes, text, and groups all implement `Node`. There is no
  separate "element type" or "attribute type" in the API you write.
- `Node` is also a `fmt.Stringer`, so `fmt.Println(n)` prints the HTML. Handy
  for debugging, but `Render` is the real interface.
- Dot imports, the idiomatic style for gomponents:

  ```go
  import (
      . "maragu.dev/gomponents"
      . "maragu.dev/gomponents/html"
  )
  ```

  They make `H1(Text("Hat Shop"))` read like HTML. They are optional; every
  other style works too. This tutorial uses them everywhere.

## Build

`steps/00-hello/main.go` renders a heading two ways: through `fmt.Println` and
through `Render(os.Stdout)`.

## Run

```sh
go run ./steps/00-hello
```

Expected output:

```
Stringer: <h1>Hat Shop</h1>
Render:   <h1>Hat Shop</h1>
```

## Exercises

1. **Mirror.** Change the heading to `H2` and add a `P(Text("Hats for every occasion."))`.
2. **Compose.** Wrap both in `Div(...)` and print the result. Which tags nest
   inside which?
3. **Break & fix.** Remove the dot from the `html` import and try to compile.
   Read the errors, then restore the dot. This is the trade-off of dot imports:
   names are unqualified (`H1`, not `html.H1`).

## Pitfalls

- The import path is `maragu.dev/gomponents`. The old
  `github.com/maragudk/gomponents` is the v0 line and its API differs.
- `Text` matters. `H1("Hat Shop")` does not compile, because a string is not a
  `Node`. That is the type safety working for you.
- `fmt.Println` adds a newline; `Render` does not.

## Next

[Step 01 — Elements, attributes, nesting](../01-elements/)
