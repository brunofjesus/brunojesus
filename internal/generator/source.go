package generator

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/yuin/goldmark/v2/ast"
)

const (
	metaTitleKey = "Title"
	metaDateKey  = "Date"

	articlesDir = "articles"
)

var (
	ErrNoTitleMetadata   = errors.New("no title metadata")
	ErrNoDateMetadata    = errors.New("no date metadata")
	ErrInvalidDateFormat = errors.New("invalid date format")
)

// loadPages walks the source directory and parses every markdown file. It
// performs no output.
func loadPages(md markdown, sourceDir string) ([]Page, error) {
	var pages []Page

	err := filepath.WalkDir(sourceDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(p, ".md") {
			return nil
		}

		page, err := loadPage(md, sourceDir, p)
		if err != nil {
			return err
		}
		pages = append(pages, page)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("error walking through %s: %w", sourceDir, err)
	}

	return pages, nil
}

func loadPage(md markdown, sourceDir, sourcePath string) (Page, error) {
	rel, err := filepath.Rel(sourceDir, sourcePath)
	if err != nil {
		return Page{}, fmt.Errorf("failed to get relative path for %s: %w", sourcePath, err)
	}
	slug := strings.TrimSuffix(filepath.ToSlash(rel), ".md")

	source, err := os.ReadFile(sourcePath)
	if err != nil {
		return Page{}, fmt.Errorf("failed to read file %s: %w", sourcePath, err)
	}

	page := Page{
		Kind:       KindPage,
		Slug:       slug,
		SourcePath: sourcePath,
		source:     source,
		doc:        md.parse(source),
	}

	if path.Dir(slug) == articlesDir {
		page.Kind = KindArticle
		page.Title, page.Date, err = articleMetadata(page.doc)
		if err != nil {
			return Page{}, fmt.Errorf("failed to extract metadata from %s: %w", sourcePath, err)
		}
	}

	return page, nil
}

func articleMetadata(doc ast.Node) (string, time.Time, error) {
	metadata := doc.(*ast.Document).Metadata()

	title, ok := metadata[metaTitleKey].(string)
	if !ok {
		return "", time.Time{}, ErrNoTitleMetadata
	}

	dateString, ok := metadata[metaDateKey].(string)
	if !ok {
		return "", time.Time{}, ErrNoDateMetadata
	}

	date, err := time.Parse(time.RFC1123Z, dateString)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("%w: %v", ErrInvalidDateFormat, err)
	}

	return title, date, nil
}
