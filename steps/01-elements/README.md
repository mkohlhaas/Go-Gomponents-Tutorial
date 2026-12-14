# Step 01 — Elements, attributes, nesting

**Goal:** write static HTML as Go expressions, and understand what an element
function actually does.

## New concepts

- An element function takes children: `Article(children ...Node) Node`.
- An attribute function takes a value: `Class("card")`, `Href("/hats")`.
- Boolean attributes take nothing: `Required()`, `Disabled()`, `Checked()`.
- **Attributes are hoisted into the tag**, everything else goes between the
  tags. Order does not matter to the output, but attributes-first is the
  convention and keeps the code readable.
- **Void elements** (`img`, `br`, `input`, `hr`, `meta`, `link`, …) have no
  closing tag. gomponents knows the list; non-attribute children passed to a
  void element are silently dropped.
- gomponents does not pretty-print. Everything renders on one line. Your
  editor's HTML preview or browser dev tools are the way to inspect it.

## Build

`steps/01-elements/main.go` builds a single hat card: heading, image, two
paragraphs, and a button.

## Run

```sh
go run ./steps/01-elements
```

Expected output, wrapped for readability:

```html
<article class="card">
  <h2>Party Hat</h2>
  <img src="/static/party-hat.svg" alt="A striped party hat" width="320" height="240">
  <p>A hat for parties. One size fits most.</p>
  <p class="price">€19.00</p>
  <button type="button">Add to cart</button>
</article>
```

The real output is a single line.

## Exercises

1. **Mirror.** Add a `Header` with an `H1` and a `Nav` with two `A` links
   around the card.
2. **Compose.** Turn the price paragraph into `P(Class("price"), Strong(Text("€19.00")))`.
   Then move `Class("price")` onto the `Strong` instead. Which element carries
   the class in the output?
3. **Break & fix.** Add `P(Text("Hello"))` as a child of `Img`. Run it. Nothing
   appears between `<img …>` and `</article>` — void elements drop children.
   Remove it and note the lesson.

## Pitfalls

- Element and attribute functions are named after the HTML, with Go casing:
  `H1`, `ColSpan`, `TabIndex`, `ID`, `SrcSet`.
- A few names are both an element and an attribute. The attribute gets a
  suffix: `Cite`/`CiteAttr`, `Form`/`FormAttr`, `Label`/`LabelAttr`,
  `StyleEl`/`Style`, `TitleEl`/`Title`, `DataEl`/`Data`.
- If a helper seems missing, check before reaching for `El`/`Attr`:

  ```sh
  go doc maragu.dev/gomponents/html | grep -i colspan
  ```

## Next

[Step 02 — Escaping and trust boundaries](../02-escaping/)
