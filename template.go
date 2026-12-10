package liquid

import (
	"bytes"
	"runtime/debug"

	"github.com/autopilot3/liquid/parser"
	"github.com/autopilot3/liquid/render"
)

// A Template is a compiled Liquid template. It knows how to evaluate itself within a variable binding environment, to create a rendered byte slice.
//
// Use Engine.ParseTemplate to create a template.
type Template struct {
	root render.Node
	cfg  *render.Config
}

func newTemplate(cfg *render.Config, source []byte, path string, line int) (tpl *Template, err SourceError) {
	defer func() {
		if r := recover(); r != nil {
			tpl = nil
			err = parser.WrapError(&PanicError{Value: r, Stack: debug.Stack()}, parser.Token{})
		}
	}()
	loc := parser.SourceLoc{Pathname: path, LineNo: line}
	root, err := cfg.Compile(string(source), loc)
	if err != nil {
		return nil, err
	}
	return &Template{root, cfg}, nil
}

// GetRoot returns the root node of the abstract syntax tree (AST) representing
// the parsed template.
func (t *Template) GetRoot() render.Node {
	return t.root
}

// Render executes the template with the specified variable bindings.
func (t *Template) Render(vars Bindings) (res []byte, err SourceError) {
	defer func() {
		if r := recover(); r != nil {
			res = nil
			err = parser.WrapError(&PanicError{Value: r, Stack: debug.Stack()}, parser.Token{})
		}
	}()
	buf := new(bytes.Buffer)
	err = render.Render(t.root, buf, vars, *t.cfg)
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// RenderString is a convenience wrapper for Render, that has string input and output.
func (t *Template) RenderString(b Bindings) (string, SourceError) {
	bs, err := t.Render(b)
	if err != nil {
		return "", err
	}
	return string(bs), nil
}

func (t *Template) FindVariables() (vars map[string]interface{}, err SourceError) {
	defer func() {
		if r := recover(); r != nil {
			vars = nil
			err = parser.WrapError(&PanicError{Value: r, Stack: debug.Stack()}, parser.Token{})
		}
	}()
	return render.FindVariables(t.root, *t.cfg)
}
