// Package tsx gives TSX the module nsgo-formula, whose Formula is the formula package's View, which links Untie and its bundled math font: an app whose TSX typesets formulas imports this package for its effect. TextView takes plugins={[{ renderMath: (math) => <Formula source={math.tex} display={math.display} /> }]}.
package tsx

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/tsx"

	formula "github.com/nsgo-dev/nsgo-formula"
)

// Module is the TSX module Formula is imported from.
const Module = "nsgo-formula"

func init() {
	tsx.Register(Module, map[string]core.Node{"Formula": formula.View{}},
		tsx.TypePrefix("Formula"), tsx.Omit("Renderer"), tsx.Enum(map[string]formula.Dialect{"tex": formula.TeX, "typst": formula.Typst}))
}
