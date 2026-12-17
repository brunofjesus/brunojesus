package generator

import (
	"bytes"
	"fmt"

	chromahtml "github.com/alecthomas/chroma/v3/formatters/html"
	highlighting "github.com/yuin/goldmark-highlighting/v3"
	meta "github.com/yuin/goldmark-meta/v2"
	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/extension"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer/html"
)

// markdown bundles the goldmark parser and the renderers used for the site
// pages and for the RSS feed content.
type markdown struct {
	parser parser.Parser
	page   html.Renderer
	feed   html.Renderer
}

func newMarkdown() markdown {
	return markdown{
		parser: parser.New(
			parser.WithExtensions(
				highlighting.Parser,
				meta.Parser,
				extension.NewTableParser(),
				extension.NewStrikethroughParser(),
			),
		),
		page: html.New(
			html.WithUnsafe(),
			html.WithExtensions(
				highlighting.NewHTMLRenderer(
					highlighting.WithFormatterOptions(
						chromahtml.WithClasses(true),
						chromahtml.WithLineNumbers(true),
					),
				),
				extension.NewTableHTMLRenderer(),
				extension.NewStrikethroughHTMLRenderer(),
			),
		),
		feed: html.New(
			html.WithUnsafe(),
			html.WithExtensions(
				extension.NewTableHTMLRenderer(),
				extension.NewStrikethroughHTMLRenderer(),
			),
		),
	}
}

func (m markdown) parse(source []byte) ast.Node {
	return m.parser.Parse(source)
}

func (m markdown) pageHTML(p Page) (string, error) {
	return renderHTML(m.page, p)
}

func (m markdown) feedHTML(p Page) (string, error) {
	return renderHTML(m.feed, p)
}

func renderHTML(r html.Renderer, p Page) (string, error) {
	var buf bytes.Buffer
	if err := r.Render(&buf, p.source, p.doc); err != nil {
		return "", fmt.Errorf("failed to render HTML for %s: %w", p.SourcePath, err)
	}
	return buf.String(), nil
}
