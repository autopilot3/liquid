package render

import (
	"fmt"
	"io"
)

const (
	MaxOutputSize = 10 * 1024 * 1024
	MaxIterations = 1000000
)

var errTooManyIterations = fmt.Errorf("loops exceed %d iterations", MaxIterations)

type sizeLimitError int

func (max sizeLimitError) Error() string {
	return fmt.Sprintf("rendered content exceeds %d bytes", int(max))
}

type limitWriter struct {
	w   io.Writer
	max int
	n   int
}

func (lw *limitWriter) Write(b []byte) (int, error) {
	lw.n += len(b)
	if lw.n > lw.max {
		return 0, sizeLimitError(lw.max)
	}
	return lw.w.Write(b)
}
