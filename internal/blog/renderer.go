package blog

import (
	"bytes"
	"fmt"
	"strings"

	chtml "github.com/alecthomas/chroma/v2/formatters/html"
	clexers "github.com/alecthomas/chroma/v2/lexers"
	cstyles "github.com/alecthomas/chroma/v2/styles"

	"github.com/yuin/goldmark"
	gmast "github.com/yuin/goldmark/ast"
	gmrenderer "github.com/yuin/goldmark/renderer"
	gmhtml "github.com/yuin/goldmark/renderer/html"
	gmutil "github.com/yuin/goldmark/util"
)

type Wrapper struct {
	Filename *string
}

func (w *Wrapper) Start(code bool, styleAttr string) string {
	if w.Filename != nil {
		styleAttr = fmt.Sprintf(" data-filename=\"%s\"%s", *w.Filename, styleAttr)
	}
	if code {
		return fmt.Sprintf(`<pre%s><code>`, styleAttr)
	}

	return fmt.Sprintf(`<pre%s>`, styleAttr)
}

func (w *Wrapper) End(code bool) string {
	if code {
		return "</code></pre>"
	}

	return "</pre>"
}

type ExtraStylesMap map[string]bytes.Buffer

type Renderer struct {
	chromaStyle string
	extraStylesMap ExtraStylesMap

	extraStylesUsed map[string]struct{}

	inner gmrenderer.NodeRenderer
}

func (r *Renderer) renderFencedCodeBlock(
	w gmutil.BufWriter, source []byte, node gmast.Node, entering bool) (gmast.WalkStatus, error) {

	fcb := node.(*gmast.FencedCodeBlock)
	lang := string(fcb.Language(source))

	info := string(fcb.Info.Value(source))

	infoTokens := strings.Split(info, " ")
	var filename *string = nil
	if len(infoTokens) > 1 {
		filename = &infoTokens[1]
	}


	lines := fcb.Lines()
	text := string(lines.Value(source))

	if entering {
		lexer := clexers.Get(lang)
		if lexer == nil {
			lexer = clexers.Fallback
		}

		style := cstyles.Get(r.chromaStyle)
		if style == nil {
			style = cstyles.Fallback
		}

		formatter := chtml.New(chtml.WithClasses(true), chtml.WithPreWrapper(&Wrapper{filename}))
		it, err := lexer.Tokenise(nil, text)
		if err != nil {
			return gmast.WalkStop, err
		}

		r.extraStylesUsed[r.chromaStyle] = struct{}{};
		if _, ok := r.extraStylesMap[r.chromaStyle]; !ok {
			var buf bytes.Buffer
			formatter.WriteCSS(&buf, style)

			r.extraStylesMap[r.chromaStyle] = buf;
		}

		err = formatter.Format(w, style, it)
		if err != nil {
			return gmast.WalkStop, err
		}
	}

	return gmast.WalkContinue, nil
}

func (r *Renderer) RegisterFuncs(registerer gmrenderer.NodeRendererFuncRegisterer) {
	r.inner.RegisterFuncs(registerer)

	// Override rendering of fenced code blocks
	registerer.Register(gmast.KindFencedCodeBlock, r.renderFencedCodeBlock)
}

func (r *Renderer) GetUsedStyles() []string {
	res := make([]string, len(r.extraStylesUsed))
	i := 0
	for k := range r.extraStylesUsed {
		res[i] = k
		i++
	}

	return res
}

func (r *Renderer) ResetUsedStyles() {
	r.extraStylesUsed = make(map[string]struct{})
}

func newRenderer(chromaStyle string, extraStyles ExtraStylesMap) *Renderer {
	if chromaStyle == "" {
		chromaStyle = "dracula"
	}

	return &Renderer{
		chromaStyle: chromaStyle,
		extraStylesMap: extraStyles,
		extraStylesUsed: make(map[string]struct{}),
		inner: gmhtml.NewRenderer(gmhtml.WithUnsafe()),
	}
}

func newMarkdownUnmarshaller(chromaStyle string, extraStyles ExtraStylesMap) (goldmark.Markdown, *Renderer) {
	r := newRenderer(chromaStyle, extraStyles)
	return goldmark.New(
		goldmark.WithRenderer(
			gmrenderer.NewRenderer(
				gmrenderer.WithNodeRenderers(gmutil.Prioritized(r, 1000)),
			),
		),
	), r
}
