package render

import (
	"fmt"
	"io"
)

const (
	// MaxOutputSize limits the bytes a single render writes.
	MaxOutputSize = 10 * 1024 * 1024
	// MaxIterations limits loop iterations in a single render, summed over all (nested) loops.
	MaxIterations = 1000000
)

var errTooManyIterations = fmt.Errorf("loops exceed %d iterations", MaxIterations)

// sizeLimitError is returned by a limitWriter that exceeded its limit.
type sizeLimitError int

func (max sizeLimitError) Error() string {
	return fmt.Sprintf("rendered content exceeds %d bytes", int(max))
}

// renderBudget is shared by all nodes of a render.
type renderBudget struct {
	iterations int
}

// limitWriter fails writes once more than max bytes were written.
type limitWriter struct {
	w   io.Writer
	max int
	n   int
}

func (lw *limitWriter) Write(b []byte) (int, error) {
	// rejected writes are counted too, so later writes keep failing even if a tag ignored the error
	lw.n += len(b)
	if lw.n > lw.max {
		return 0, sizeLimitError(lw.max)
	}
	return lw.w.Write(b)
}
