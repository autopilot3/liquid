package liquid

import (
	"fmt"
	"sync"
	"testing"

	"github.com/autopilot3/liquid/render"
	"github.com/stretchr/testify/require"
)

func TestTemplate_RenderString(t *testing.T) {
	engine := NewEngine()
	tpl, err := engine.ParseTemplate([]byte(`{{ "hello world" | capitalize }}`))
	require.NoError(t, err)
	out, err := tpl.RenderString(testBindings)
	require.NoError(t, err)
	require.Equal(t, "Hello world", out)
}

func TestTemplate_RenderRecoversFilterPanic(t *testing.T) {
	engine := NewEngine()
	engine.RegisterFilter("boom", func(s string) string {
		var runes []rune
		return string(runes[:len(s)-10])
	})
	tpl, err := engine.ParseTemplateLocation([]byte(`{{ "hello" | boom }}`), "path1", 1)
	require.NoError(t, err)
	_, err = tpl.RenderString(testBindings)
	var panicErr *PanicError
	require.ErrorAs(t, err, &panicErr)
	require.NotEmpty(t, panicErr.Stack)
	require.Equal(t, "path1", err.Path())
	require.Equal(t, 1, err.LineNumber())
	// the message has the location but not the stack
	require.Equal(t, "Liquid error (line 1): panic: runtime error: slice bounds out of range [:-5] in path1", err.Error())

	tpl, err = engine.ParseString(`{{ "hello" | boom }}`)
	require.NoError(t, err)
	_, err = tpl.RenderString(testBindings)
	require.Equal(t, `Liquid error: panic: runtime error: slice bounds out of range [:-5] in {{ "hello" | boom }}`, err.Error())
	// FindVariables applies filters too
	_, err = tpl.FindVariables()
	require.Equal(t, `Liquid error: panic: runtime error: slice bounds out of range [:-5] in {{ "hello" | boom }}`, err.Error())
}

func TestTemplate_RecoversTagPanic(t *testing.T) {
	engine := NewEngine()
	engine.RegisterTag("boom", func(render.Context) (string, error) {
		panic("boom")
	})
	tpl, err := engine.ParseString(`{% boom %}`)
	require.NoError(t, err)

	var panicErr *PanicError
	_, err = tpl.RenderString(testBindings)
	require.ErrorAs(t, err, &panicErr)
	require.Equal(t, "Liquid error: panic: boom", err.Error())

	panicErr = nil
	_, err = tpl.FindVariables()
	require.ErrorAs(t, err, &panicErr)
	require.Equal(t, "Liquid error: panic: boom", err.Error())
}

func TestTemplate_ParseRecoversPanic(t *testing.T) {
	_, err := NewEngine().Delims("", "", "", "").ParseString("x")
	var panicErr *PanicError
	require.ErrorAs(t, err, &panicErr)
	require.Equal(t, "Liquid error: panic: runtime error: index out of range [2] with length 1", err.Error())
}

func TestTemplate_StatementSelectorIsNotAnExpression(t *testing.T) {
	for _, src := range []string{
		`{{ %assign x = 1 }}`,
		`{{ %loop x in y }}`,
		`{% if %assign x = 1 %}{% endif %}`,
		`{%case {%when 0%}{%endcase%}`,
	} {
		_, err := NewEngine().ParseString(src)
		require.ErrorContains(t, err, "syntax error", src)
	}
}

func TestTemplate_CaptureInternalKeys(t *testing.T) {
	for _, test := range []struct {
		src          string
		renderPanics bool
	}{
		{
			src:          `{% capture $LOOP_VARS$ %}x{% endcapture %}{% for a in arr %}{{ a.c }}{% endfor %}`,
			renderPanics: true,
		},
		{
			src: `{% capture $ASSIGNED_VARS$ %}x{% endcapture %}{% assign y = 1 %}`,
		},
		{
			src: `{% capture $ASSIGNED_VARS$ %}x{% endcapture %}`,
		},
	} {
		tpl, err := NewEngine().ParseString(test.src)
		require.NoError(t, err, test.src)
		var panicErr *PanicError
		_, err = tpl.FindVariables()
		require.ErrorAs(t, err, &panicErr, test.src)
		_, err = tpl.RenderString(Bindings{"arr": []int{1}})
		if test.renderPanics {
			require.ErrorAs(t, err, &panicErr, test.src)
		} else {
			require.NoError(t, err, test.src)
		}
	}
}

func TestTemplate_SetSourcePath(t *testing.T) {
	engine := NewEngine()
	engine.RegisterTag("sourcepath", func(c render.Context) (string, error) {
		return c.SourceFile(), nil
	})
	tpl, err := engine.ParseTemplateLocation([]byte(`{% sourcepath %}`), "source.md", 1)
	require.NoError(t, err)
	out, err := tpl.RenderString(testBindings)
	require.NoError(t, err)
	require.Equal(t, "source.md", out)

	src := []byte(`{{ n | undefined_filter }}`)
	t1, err := engine.ParseTemplateLocation(src, "path1", 1)
	require.NoError(t, err)
	t2, err := engine.ParseTemplateLocation(src, "path2", 1)
	require.NoError(t, err)
	_, err = t1.Render(Bindings{})
	require.Error(t, err)
	require.Equal(t, "path1", err.Path())
	_, err = t2.Render(Bindings{})
	require.Error(t, err)
	require.Equal(t, "path2", err.Path())
}

func TestTemplate_Parse_race(t *testing.T) {
	var (
		engine = NewEngine()
		count  = 10
		wg     sync.WaitGroup
	)
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(i int) {
			path := fmt.Sprintf("path %d", i)
			_, err := engine.ParseTemplateLocation([]byte("{{ syntax error }}"), path, i)
			require.Error(t, err)
			require.Equal(t, path, err.Path())
			wg.Done()
		}(i)
	}
	wg.Wait()
}

func TestTemplate_Render_race(t *testing.T) {
	src := []byte(`{{ n | undefined_filter }}`)
	engine := NewEngine()

	var (
		count = 10
		paths = make([]string, count)
		ts    = make([]*Template, count)
		wg    sync.WaitGroup
	)
	for i := 0; i < count; i++ {
		paths[i] = fmt.Sprintf("path %d", i)
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			var err error
			ts[i], err = engine.ParseTemplateLocation(src, paths[i], i)
			require.NoError(t, err)
		}(i)
	}
	wg.Wait()

	var wg2 sync.WaitGroup
	for i := 0; i < count; i++ {
		wg2.Add(1)
		go func(i int) {
			defer wg2.Done()
			_, err := ts[i].Render(Bindings{})
			require.Error(t, err)
			require.Equal(t, paths[i], err.Path())
		}(i)
	}
	wg2.Wait()
}

func BenchmarkTemplate_Render(b *testing.B) {
	engine := NewEngine()
	bindings := Bindings{"a": "string value"}
	tpl, err := engine.ParseString(`{% for i in (1..1000) %}{% if i > 500 %}{{a}}{% else %}0{% endif %}{% endfor %}`)
	if err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tpl.Render(bindings)
	}
}
