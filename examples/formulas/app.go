// Command formulas shows math in an NSGo app: a document whose TeX formulas a text view typesets, a Typst formula of its own that copies as MathML and TeX, and a chat reply that streams formulas in without flashing errors while they are incomplete.
package main

import (
	"time"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	formula "github.com/nsgo-dev/nsgo-formula"
)

const document = "# Formulas\n\n" +
	"A list stays smooth at $60$ frames a second, $16.7\\,\\text{ms}$ each:\n\n" +
	"$$\nt_{\\text{frame}} = \\tfrac{1000}{60}\\,\\text{ms}\n$$\n\n" +
	"Select a formula and copy it: the clipboard gets its TeX, Presentation MathML and the source as `text/x-tex`.\n"

// typst is a formula written in Typst, shown on its own.
const typst = "sum_(k=1)^n k = (n(n+1))/2"

const reply = "The roots of $ax^2+bx+c=0$ are\n\n" +
	"$$\nx = \\frac{-b \\pm \\sqrt{b^2-4ac}}{2a}\n$$\n\n" +
	"and they are real when $b^2 \\ge 4ac$."

// Root is the app's screen.
func Root(cx *core.Scope) core.Node {
	copied := core.NewSignal(cx, false)
	return core.Scroll{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
		core.View{Style: core.Style{Padding: core.All(24), PaddingEnv: core.EnvAll(core.EnvSafeArea), Gap: 16}, Children: []core.Node{
			ui.TextView{TestID: "document", Markdown: document, Selectable: true, Plugins: []textview.Plugin{formula.Plugin()}},
			formula.View{TestID: "typst", Source: typst, Dialect: formula.Typst, Display: true, Style: core.Style{FontSize: 20, AlignSelf: core.AlignCenter}},
			ui.Button{Text: "Copy the Typst formula", TestID: "copy", Variant: ui.ButtonSecondary, OnPress: func() {
				formula.Copy(cx, typst, formula.Typst, true)
				copied.Set(true)
			}},
			core.Show{When: copied.Get, Then: func(cx *core.Scope) core.Node {
				return core.Text{TestID: "copied", Content: "Copied as text, MathML and Typst."}
			}},
			chat(cx),
		}},
	}}
}

// chat streams a reply with formulas in it, a few characters at a time, as an AI chat does.
func chat(cx *core.Scope) core.Node {
	streamed := core.NewSignal(cx, "")
	streaming := core.NewSignal(cx, false)
	var step func()
	step = func() {
		sent := streamed.GetUntracked()
		if len(sent) >= len(reply) {
			streaming.Set(false)
			return
		}
		streamed.Set(reply[:min(len(reply), len(sent)+4)])
		cx.AfterFunc(30*time.Millisecond, step)
	}
	// While the reply streams, a formula still arriving shows what parses and hides the errors of what has yet to come; once it ends, any error left shows.
	streamingMath := textview.Plugin{RenderMath: func(cx *core.Scope, m textview.Math) core.Node {
		return formula.View{Source: m.TeX, Display: m.Display, StreamingFunc: streaming.Get}
	}}
	return core.View{Style: core.Style{Gap: 12}, Children: []core.Node{
		ui.Button{Text: "Stream a reply", TestID: "stream", Disabled: streaming.Get, OnPress: func() {
			streamed.Set("")
			streaming.Set(true)
			step()
		}},
		ui.TextView{TestID: "reply", MarkdownFunc: streamed.Get, Selectable: true, Options: textview.Options{Streaming: true}, Plugins: []textview.Plugin{streamingMath}},
	}}
}

func main() { nsgo.Run(Root) }
