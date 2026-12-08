package generator

import (
	"fmt"
	"os"
	"path/filepath"

	chromahtml "github.com/alecthomas/chroma/v3/formatters/html"
	"github.com/alecthomas/chroma/v3/styles"
)

var codeThemes = []string{
	"catppuccin-frappe",
	"catppuccin-latte",
}

func (g *Generator) writeStylesheets() error {
	for _, theme := range codeThemes {
		if err := g.writeStylesheet(theme); err != nil {
			return err
		}
	}
	return nil
}

func (g *Generator) writeStylesheet(theme string) error {
	formatter := chromahtml.New(
		chromahtml.WithClasses(true),
		chromahtml.WithLineNumbers(true),
	)

	name := filepath.Join(g.cfg.StaticDir, "assets", "css", "code-"+theme+".css")
	f, err := os.Create(name)
	if err != nil {
		return err
	}

	err = formatter.WriteCSS(f, styles.Get(theme))
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return fmt.Errorf("failed to write %s: %w", name, err)
	}
	return nil
}
