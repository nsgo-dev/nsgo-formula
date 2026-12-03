# NSGo Formula

English | [简体中文](README.zh-CN.md)

Native math for [NSGo](https://github.com/nsgo-dev/nsgo) apps. [Untie](https://github.com/caelyreth/untie) lays out TeX and Typst formulas, and this module draws them on a canvas in New Computer Modern Math, inline on their text's baseline or as display formulas of their own. Formulas follow the text's size and color, wrap a display formula that is too wide at its relations and operators, read to assistive technology as what they say in English or Chinese, and copy as TeX and Presentation MathML.

## Install

```sh
go get github.com/nsgo-dev/nsgo-formula
```

The module embeds its 1.4 MB math font; an app links it, Untie and the font only when it imports this module.

## Typeset a TextView's formulas

Give a text view the plugin, and its `$…$`, `$$…$$`, `\(…\)` and `\[…\]` formulas are typeset:

```go
import (
	"github.com/nsgo-dev/nsgo/base/textview"

	formula "github.com/nsgo-dev/nsgo-formula"
)

textview.TextView{Markdown: source, Plugins: []textview.Plugin{formula.Plugin()}}
```

The same `Plugins` field works on `ui.TextView`, and `textview.Provide` gives the plugin to every text view below a scope. `formula.Plugin()` uses the default renderer; `formula.NewRenderer(formula.Fonts{…})` makes one with your own math, text and fallback fonts, and its `Plugin()` method typesets with them.

`formula.View` shows a formula anywhere else: `Source` in `Dialect` (`formula.TeX` or `formula.Typst`), `Display` for a formula on a line of its own.

## Streaming replies

While a reply streams in, a formula's source is often incomplete. Give the views `StreamingFunc` and they show what parses so far without marking what has yet to arrive as errors; once the function reports false, any error left shows, without rebuilding the view:

```go
streamingMath := textview.Plugin{RenderMath: func(cx *core.Scope, m textview.Math) core.Node {
	return formula.View{Source: m.TeX, Display: m.Display, StreamingFunc: streaming.Get}
}}

ui.TextView{MarkdownFunc: reply.Get, Options: textview.Options{Streaming: true}, Plugins: []textview.Plugin{streamingMath}}
```

## Copy as MathML and TeX

Selecting a formula in a selectable text view and copying it writes its TeX between `$` or `$$` as plain text, Presentation MathML (`application/mathml+xml`) and its source (`text/x-tex`). Copy one yourself with `formula.Copy(cx, source, dialect, display)`, which writes `text/x-typst` for Typst; `formula.MathML` and `formula.ClipboardItem` give the same representations without the clipboard. Where the platform writes only plain text, the copy is the source.

## TSX

Import the `tsx` package for its effect in the Go host, next to NSGo's `tsx/textview` or `tsx/ui`. It registers `Formula` in the TSX module `nsgo-formula`, and `go tool nsgo check` writes its types to `.nsgo/types/nsgo-formula.d.ts`.

```go
import _ "github.com/nsgo-dev/nsgo-formula/tsx"
```

```tsx
import { TextView } from "nsgo/base";
import { Formula } from "nsgo-formula";

<TextView markdown={source}
  plugins={[{ renderMath: (math) => <Formula source={math.tex} display={math.display} /> }]} />
```

`Formula` takes `source`, `dialect` (`"tex"` or `"typst"`, `FormulaDialect`), `display`, `streaming`, `accessibilityLabel` and the usual styling props; it uses the default renderer. A sandboxed bundle imports it only when its `tsx.Sandbox` lists `"nsgo-formula"` in `Modules`.

## Platforms

| Platform | How formulas are typeset | Checked by CI |
| --- | --- | --- |
| macOS, Windows, Linux | In the app, the font parsed off the main thread | Tests on macOS, headless and native |
| iOS, iPadOS, Android | In the app, as on desktops | Vetted |
| watchOS | In the app, drawn through the SwiftUI and Core Graphics canvas host | Vetted |
| Web | In a dedicated Web Worker, `nsgo-worker.js`, which the nsgo tool writes next to the app; in the page where the browser has no `Worker` | Tests in Chrome |
| HarmonyOS, WeChat mini programs | In the app's own WebAssembly instance | Vetted |

On the web the worker reuses the page's compiled module, so it fetches and compiles nothing again; a page that loads the app from another origin starts it from a `Blob` instead. Until the font has loaded, a formula is an empty em square.

## Example

[`examples/formulas`](examples/formulas) shows a document with inline and display formulas, a Typst formula copied as MathML, and a chat reply that streams formulas in:

```sh
go tool nsgo dev examples/formulas
```

## Development

```sh
go tool nsgo check
go tool nsgo test
go tool nsgo test -target macos
go tool nsgo test -target web
```

## License

Apache License 2.0; see [LICENSE](LICENSE) and [NOTICE](NOTICE), which credits Untie (MIT or Apache 2.0) and its MyGo adapter, and New Computer Modern Math, under the GUST Font License ([fonts/LICENSE](fonts/LICENSE)).
