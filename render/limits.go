package render

import (
	"fmt"
	"io"

	"github.com/autopilot3/liquid/values"
)

const (
	// MaxOutputSize limits the bytes a single render writes.
	MaxOutputSize = 10 * 1024 * 1024
	// MaxIterations limits loop iterations in a single render, summed over all (nested) loops.
	MaxIterations = 1000000
	// cancelCheckInterval is how often (in iterations) loops check the engine context.
	cancelCheckInterval = 1024
)

var (
	errOutputTooBig      = fmt.Errorf("output exceeds %d bytes", MaxOutputSize)
	errCaptureTooBig     = fmt.Errorf("captured content exceeds %d bytes", values.MaxVariableSize)
	errTooManyIterations = fmt.Errorf("loops exceed %d iterations", MaxIterations)
)

// renderBudget is shared by all nodes of a render.
type renderBudget struct {
	iterations int
}

// limitWriter fails once more than max bytes are written. The error is sticky,
// so writes whose errors are ignored still can't grow the output.
type limitWriter struct {
	w      io.Writer
	max    int
	tooBig error
	n      int
	err    error
}

func (lw *limitWriter) Write(b []byte) (int, error) {
	if lw.err != nil {
		return 0, lw.err
	}
	if lw.n+len(b) > lw.max {
		lw.err = lw.tooBig
		return 0, lw.err
	}
	lw.n += len(b)
	return lw.w.Write(b)
}
