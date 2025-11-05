package buffer

import "go.k6.io/k6/js/modules"

const importPath = "k6/x/buffer"

func init() {
	modules.Register(importPath, new(rootModule))
}
