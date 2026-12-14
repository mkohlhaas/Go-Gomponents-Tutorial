package main

// css is deliberately small: enough to look tidy, not enough to distract from
// the components. It is rendered through StyleEl(Raw(css)).
const css = `
:root {
	--ink: #1f2933;
	--muted: #616e7c;
	--line: #d9e2ec;
	--accent: #b83280;
	--bg: #faf9fb;
}
* { box-sizing: border-box; }
body {
	margin: 0;
	font-family: system-ui, -apple-system, "Segoe UI", sans-serif;
	line-height: 1.5;
	color: var(--ink);
	background: var(--bg);
}
.page { min-height: 100vh; display: flex; flex-direction: column; }
.container { width: min(960px, 100% - 2rem); margin-inline: auto; }
.nav { background: #fff; border-bottom: 1px solid var(--line); }
.nav .container { display: flex; align-items: center; justify-content: space-between; padding: 0.75rem 0; }
.brand { color: var(--ink); font-weight: 700; text-decoration: none; }
.nav-links { display: flex; gap: 1rem; }
.nav-link { color: var(--muted); text-decoration: none; }
.nav-link.is-active { color: var(--accent); font-weight: 600; }
main.container { flex: 1; padding: 2rem 0; }
h1, h2, h3 { line-height: 1.2; }
.hat-list { display: grid; grid-template-columns: repeat(auto-fill, minmax(240px, 1fr)); gap: 1rem; padding: 0; list-style: none; }
.card { background: #fff; border: 1px solid var(--line); border-radius: 0.5rem; padding: 1rem; }
.card a { color: inherit; text-decoration: none; }
.card a:hover { color: var(--accent); }
.card-detail { max-width: 560px; padding: 1.5rem; }
.card-feature { border: 2px solid var(--accent); }
.badge { display: inline-block; border-radius: 999px; background: #e6f6ec; color: #0b7a3e; font-size: 0.75rem; padding: 0.15rem 0.5rem; }
.badge-muted { background: #f1f3f5; color: var(--muted); }
.price { font-weight: 600; }
.empty { color: var(--muted); font-style: italic; }
button, .button { display: inline-block; font: inherit; padding: 0.5rem 0.9rem; border: 0; border-radius: 0.4rem; background: var(--accent); color: #fff; cursor: pointer; text-decoration: none; }
.error-page { background: #fff; border: 1px solid var(--line); border-radius: 0.5rem; padding: 2rem; }
.form { display: grid; gap: 1rem; max-width: 460px; background: #fff; border: 1px solid var(--line); border-radius: 0.5rem; padding: 1.5rem; }
.field { display: grid; gap: 0.35rem; }
.field label { font-weight: 600; }
.field input:not([type="checkbox"]), .field textarea { width: 100%; font: inherit; padding: 0.5rem 0.6rem; border: 1px solid var(--line); border-radius: 0.4rem; background: #fff; }
.field.checkbox label { display: flex; align-items: center; gap: 0.5rem; font-weight: 400; }
.error { margin: 0; color: #b00020; font-size: 0.875rem; }
.form-error { color: #b00020; }
.form-actions { display: flex; align-items: center; gap: 1rem; }
.form-actions a { color: var(--muted); }
footer { border-top: 1px solid var(--line); color: var(--muted); font-size: 0.875rem; padding: 1rem 0; }
`
