package main

import (
	"bytes"
	"html"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	goldmarkhtml "github.com/yuin/goldmark/renderer/html"
	"go.abhg.dev/goldmark/anchor"
)

// anchorTexter adds a "#" anchor link to h1–h4 only, like the original.
type anchorTexter struct{}

func (anchorTexter) AnchorText(h *anchor.HeaderInfo) []byte {
	if h.Level <= 4 {
		return []byte("#")
	}
	return nil
}

var md = goldmark.New(
	goldmark.WithExtensions(
		extension.GFM,
		highlighting.NewHighlighting(
			highlighting.WithFormatOptions(chromahtml.WithClasses(true)),
			highlighting.WithGuessLanguage(true),
		),
		&anchor.Extender{
			Texter:     anchorTexter{},
			Position:   anchor.After,
			Attributer: anchor.Attributes{"class": "anchor", "aria-hidden": "true"},
		},
	),
	goldmark.WithParserOptions(parser.WithAutoHeadingID()),
	goldmark.WithRendererOptions(goldmarkhtml.WithUnsafe()),
)

const styles = /* css */ `
  :root {
    --bg: #fdfdfc;
    --surface: #f6f5f2;
    --text: #1f2328;
    --text-soft: #57606a;
    --accent: #0b66c3;
    --border: #e3e1dc;
    --code-bg: #f4f2ee;
    --mark: #fff3bf;
    --radius: 8px;
    color-scheme: light dark;
  }

  @media (prefers-color-scheme: dark) {
    :root {
      --bg: #16181d;
      --surface: #1d2026;
      --text: #e3e5e8;
      --text-soft: #9aa3ad;
      --accent: #5ca8ff;
      --border: #2c2f36;
      --code-bg: #1d2026;
      --mark: #4d3f00;
    }
  }

  * { box-sizing: border-box; }

  html { -webkit-text-size-adjust: 100%; }

  body {
    margin: 0;
    background: var(--bg);
    color: var(--text);
    font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto,
      "Helvetica Neue", Arial, sans-serif;
    font-size: 17px;
    line-height: 1.65;
    -webkit-font-smoothing: antialiased;
  }

  main {
    max-width: 46rem;
    margin: 0 auto;
    padding: 4rem 1.5rem 6rem;
  }

  /* ---------- headings ---------- */
  h1, h2, h3, h4, h5, h6 {
    line-height: 1.25;
    font-weight: 650;
    letter-spacing: -0.015em;
    margin: 2.2em 0 0.6em;
    scroll-margin-top: 2rem;
  }
  h1 { font-size: 2.1rem; margin-top: 0; }
  h2 {
    font-size: 1.5rem;
    padding-bottom: 0.35em;
    border-bottom: 1px solid var(--border);
  }
  h3 { font-size: 1.2rem; }
  h4 { font-size: 1.05rem; }
  h5, h6 { font-size: 0.95rem; color: var(--text-soft); }

  /* heading anchor links */
  h1 .anchor, h2 .anchor, h3 .anchor, h4 .anchor {
    margin-left: 0.4em;
    opacity: 0;
    text-decoration: none;
    color: var(--text-soft);
    font-weight: 400;
    transition: opacity 0.15s;
  }
  h1:hover .anchor, h2:hover .anchor, h3:hover .anchor, h4:hover .anchor {
    opacity: 1;
  }

  p { margin: 0 0 1.1em; }

  a { color: var(--accent); text-decoration: none; }
  a:hover { text-decoration: underline; }

  strong { font-weight: 650; }
  mark { background: var(--mark); border-radius: 3px; padding: 0 2px; }

  hr {
    border: none;
    border-top: 1px solid var(--border);
    margin: 2.5em 0;
  }

  /* ---------- lists ---------- */
  ul, ol { padding-left: 1.6em; margin: 0 0 1.1em; }
  li { margin: 0.3em 0; }
  li > ul, li > ol { margin-bottom: 0; }

  /* task lists */
  li:has(> input[type="checkbox"]) { list-style: none; margin-left: -1.4em; }
  li > input[type="checkbox"] { margin-right: 0.5em; accent-color: var(--accent); }

  /* ---------- code ---------- */
  code {
    font-family: ui-monospace, "SF Mono", "Cascadia Code", "JetBrains Mono",
      Menlo, Consolas, monospace;
    font-size: 0.875em;
  }
  :not(pre) > code {
    background: var(--code-bg);
    border: 1px solid var(--border);
    border-radius: 5px;
    padding: 0.12em 0.35em;
  }
  pre {
    background: var(--code-bg);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    padding: 1rem 1.2rem;
    overflow-x: auto;
    line-height: 1.55;
    margin: 0 0 1.3em;
  }
  pre code { background: none; border: none; padding: 0; }

  /* ---------- blockquote ---------- */
  blockquote {
    margin: 0 0 1.1em;
    padding: 0.1em 1.2em;
    border-left: 3px solid var(--accent);
    background: var(--surface);
    border-radius: 0 var(--radius) var(--radius) 0;
    color: var(--text-soft);
  }
  blockquote > :first-child { margin-top: 0.7em; }
  blockquote > :last-child { margin-bottom: 0.7em; }

  /* ---------- tables ---------- */
  table {
    border-collapse: collapse;
    width: 100%;
    margin: 0 0 1.3em;
    font-size: 0.95em;
    display: block;
    overflow-x: auto;
  }
  th, td {
    border: 1px solid var(--border);
    padding: 0.5em 0.9em;
    text-align: left;
  }
  th { background: var(--surface); font-weight: 650; }
  tbody tr:nth-child(even) { background: var(--surface); }

  /* ---------- media ---------- */
  img, video {
    max-width: 100%;
    border-radius: var(--radius);
  }

  /* ---------- footer ---------- */
  .mdv-footer {
    margin-top: 4rem;
    padding-top: 1rem;
    border-top: 1px solid var(--border);
    color: var(--text-soft);
    font-size: 0.8rem;
  }

  @media print {
    body { font-size: 12pt; }
    main { padding: 0; max-width: none; }
    .mdv-footer { display: none; }
  }

  /* ---------- chroma syntax highlighting (github-ish, auto light/dark) ---------- */
  .chroma { background: var(--code-bg); }
  .chroma .c, .chroma .c1, .chroma .cm, .chroma .cs, .chroma .ch { color: #6a737d; font-style: italic; }
  .chroma .k, .chroma .kc, .chroma .kd, .chroma .kn, .chroma .kp, .chroma .kr { color: #d73a49; }
  .chroma .s, .chroma .sa, .chroma .sb, .chroma .sc, .chroma .dl, .chroma .sd,
  .chroma .s2, .chroma .se, .chroma .sh, .chroma .si, .chroma .sx, .chroma .sr,
  .chroma .s1, .chroma .ss, .chroma .na { color: #032f62; }
  .chroma .m, .chroma .mb, .chroma .mf, .chroma .mh, .chroma .mi, .chroma .il,
  .chroma .mo, .chroma .l, .chroma .no { color: #005cc5; }
  .chroma .nf, .chroma .nc, .chroma .nt, .chroma .nn, .chroma .nd { color: #6f42c1; }
  .chroma .nb, .chroma .kt { color: #e36209; }
  .chroma .nv, .chroma .vc, .chroma .vg, .chroma .vi { color: #e36209; }
  .chroma .cp, .chroma .cpf { color: #005cc5; }
  .chroma .gi { background: #f0fff4; color: #22863a; }
  .chroma .gd { background: #ffeef0; color: #b31d28; }

  @media (prefers-color-scheme: dark) {
    .chroma .c, .chroma .c1, .chroma .cm, .chroma .cs, .chroma .ch { color: #8b949e; }
    .chroma .k, .chroma .kc, .chroma .kd, .chroma .kn, .chroma .kp, .chroma .kr { color: #ff7b72; }
    .chroma .s, .chroma .sa, .chroma .sb, .chroma .sc, .chroma .dl, .chroma .sd,
    .chroma .s2, .chroma .se, .chroma .sh, .chroma .si, .chroma .sx, .chroma .sr,
    .chroma .s1, .chroma .ss, .chroma .na { color: #a5d6ff; }
    .chroma .m, .chroma .mb, .chroma .mf, .chroma .mh, .chroma .mi, .chroma .il,
    .chroma .mo, .chroma .l, .chroma .no { color: #79c0ff; }
    .chroma .nf, .chroma .nc, .chroma .nt, .chroma .nn, .chroma .nd { color: #d2a8ff; }
    .chroma .nb, .chroma .kt { color: #ffa657; }
    .chroma .nv, .chroma .vc, .chroma .vg, .chroma .vi { color: #ffa657; }
    .chroma .cp, .chroma .cpf { color: #79c0ff; }
    .chroma .gi { background: #0f2417; color: #7ee787; }
    .chroma .gd { background: #2d1214; color: #ffa198; }
  }
`

const liveReloadScript = /* js */ `
  new EventSource("/__events").onmessage = () => {
    const y = window.scrollY;
    fetch(location.href)
      .then((r) => r.text())
      .then((html) => {
        const doc = new DOMParser().parseFromString(html, "text/html");
        document.querySelector("main").innerHTML = doc.querySelector("main").innerHTML;
        window.scrollTo(0, y);
      });
  };
`

func renderPage(markdown []byte, title string) string {
	var body bytes.Buffer
	if err := md.Convert(markdown, &body); err != nil {
		body.Reset()
		body.WriteString("<p>Could not render markdown: " + html.EscapeString(err.Error()) + "</p>")
	}

	safeTitle := html.EscapeString(title)
	return `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>` + safeTitle + `</title>
<style>` + styles + `</style>
</head>
<body>
<main>
` + body.String() + `
<div class="mdv-footer">` + safeTitle + ` · rendered by mdv</div>
</main>
<script>` + liveReloadScript + `</script>
</body>
</html>`
}
