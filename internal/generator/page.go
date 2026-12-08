package generator

import (
	"time"

	"github.com/yuin/goldmark/v2/ast"
)

type Kind int

const (
	KindPage Kind = iota
	KindArticle
)

// Page is a parsed markdown source file. Title and Date are always set for
// articles and may be empty for plain pages.
type Page struct {
	Kind       Kind
	Slug       string // e.g. articles/foo
	SourcePath string // e.g. data/articles/foo.md
	Title      string
	Date       time.Time

	source []byte
	doc    ast.Node
}

func (p Page) IsArticle() bool {
	return p.Kind == KindArticle
}
