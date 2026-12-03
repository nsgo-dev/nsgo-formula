package main

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestMain gives the platform the main thread under nsgo test -target.
func TestMain(m *testing.M) { nsgotest.Main(m) }

func start(t *testing.T) *nsgotest.App {
	t.Helper()
	return nsgotest.Start(t, Root, nsgotest.Size(760, 1400), nsgotest.Environment(core.Environment{Locale: "en-US"}))
}

// typeset waits until each selector is one canvas with ink.
func typeset(t *testing.T, app *nsgotest.App, selectors ...string) {
	t.Helper()
	app.WaitUntil(10*time.Second, func() bool {
		for _, sel := range selectors {
			if vs := app.Query(sel); len(vs) != 1 || vs[0].Kind != nsgotest.KindCanvas || len(vs[0].Ops) == 0 {
				return false
			}
		}
		return true
	})
}

// The document's formulas, inline and display, and the Typst formula are typeset and read as what they say.
func TestDocumentTypesetsItsFormulas(t *testing.T) {
	app := start(t)
	typeset(t, app, "label:60", "label:16.7 ms", "label:t sub frame equals 1000 over 60 ms", "id:typst")
	if label := app.Find("id:typst").Props.Label; label == "" || label == typst {
		t.Errorf("the Typst formula reads %q", label)
	}
	// The display formula fits its block on one line, so it draws at about the block's font size, not squeezed into its box.
	if scale := drawScale(app.Find("label:t sub frame equals 1000 over 60 ms")); scale < 10 {
		t.Errorf("the display formula draws at scale %v, squeezed into its box", scale)
	}
	app.Screenshot("formulas")
}

// drawScale is the scale a formula's canvas draws its em-unit paths at: its font size.
func drawScale(v *nsgotest.View) float32 {
	for _, op := range v.Ops {
		if op.Kind == core.DrawScale {
			return op.X
		}
	}
	return 0
}

// The copy button writes the Typst formula as text, MathML and Typst source.
func TestCopyWritesMathMLAndSource(t *testing.T) {
	app := start(t)
	app.Press("id:copy")
	app.WaitFor("id:copied", 5*time.Second)
	if app.Clipboard != typst {
		t.Errorf("the clipboard's text is %q, want %q", app.Clipboard, typst)
	}
	if len(app.ClipboardItems) != 1 {
		t.Fatalf("the clipboard has %d items, want 1", len(app.ClipboardItems))
	}
	types := map[string]string{}
	for _, r := range app.ClipboardItems[0].Representations {
		types[r.Type] = string(r.Data)
	}
	if types["text/x-typst"] != typst || types["application/mathml+xml"] == "" {
		t.Errorf("the clipboard holds %v, want Typst source and MathML", types)
	}
}

// A streamed reply typesets its formulas as they arrive and ends with all three drawn.
func TestReplyStreamsFormulasIn(t *testing.T) {
	app := start(t)
	app.Press("id:stream")
	app.WaitUntil(10*time.Second, func() bool {
		return app.Exists("text:and they are real when ") || app.Exists("label:b squared is greater than or equal to 4 a c")
	})
	app.WaitUntil(10*time.Second, func() bool { return !app.Find("id:stream").Props.Disabled })
	var canvases int
	var visit func(*nsgotest.View)
	visit = func(v *nsgotest.View) {
		if v.Kind == nsgotest.KindCanvas && len(v.Ops) > 0 {
			canvases++
		}
		for _, c := range v.Children {
			visit(c)
		}
	}
	app.WaitUntil(10*time.Second, func() bool {
		canvases = 0
		visit(app.Find("id:reply"))
		return canvases == 3
	})
}
