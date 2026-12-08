package generator

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/a-h/templ"
	"github.com/brunofjesus/brunojesus/internal/layout"
	"github.com/brunofjesus/brunojesus/internal/rss"
	"github.com/brunofjesus/brunojesus/internal/sitemap"
)

type Generator struct {
	cfg Config
	md  markdown
}

func New(cfg Config) *Generator {
	return &Generator{cfg: cfg, md: newMarkdown()}
}

// Run generates the whole site into the output directory.
func (g *Generator) Run() error {
	if err := g.cleanOutput(); err != nil {
		return fmt.Errorf("error cleaning output directory: %w", err)
	}

	pages, err := loadPages(g.md, g.cfg.SourceDir)
	if err != nil {
		return err
	}

	for _, p := range pages {
		if err := g.writePage(p); err != nil {
			return err
		}
	}

	articles := articlesByDate(pages)

	if err := g.writeArticleList(articles); err != nil {
		return fmt.Errorf("error rendering articles page: %w", err)
	}

	if err := g.writeFeed(articles); err != nil {
		return fmt.Errorf("error rendering RSS feed: %w", err)
	}

	if err := g.writeSitemap(pages); err != nil {
		return fmt.Errorf("error rendering sitemap: %w", err)
	}

	// Stylesheets are written to the static directory, so they must be
	// generated before it is copied.
	if err := g.writeStylesheets(); err != nil {
		return fmt.Errorf("error generating stylesheets: %w", err)
	}

	if err := g.copyStatic(); err != nil {
		return fmt.Errorf("error copying static files: %w", err)
	}

	return nil
}

// articlesByDate returns the articles sorted from oldest to newest.
func articlesByDate(pages []Page) []Page {
	var articles []Page
	for _, p := range pages {
		if p.IsArticle() {
			articles = append(articles, p)
		}
	}
	slices.SortStableFunc(articles, func(a, b Page) int {
		return a.Date.Compare(b.Date)
	})
	return articles
}

func (g *Generator) writePage(p Page) error {
	body, err := g.md.pageHTML(p)
	if err != nil {
		return err
	}

	err = g.writeComponent(p.Slug+".html", layout.Page(p.Title, body, p.Date))
	if err != nil {
		return fmt.Errorf("failed to write page %s: %w", p.SourcePath, err)
	}
	return nil
}

func (g *Generator) writeArticleList(articles []Page) error {
	items := make([]layout.PageMetadata, 0, len(articles))
	for _, a := range articles {
		items = append(items, layout.PageMetadata{
			Title:    a.Title,
			Date:     a.Date,
			FileName: a.Slug,
		})
	}

	return g.writeComponent("articles.html", layout.Articles(items))
}

func (g *Generator) writeFeed(articles []Page) error {
	items := make([]rss.Item, 0, len(articles))
	for _, a := range articles {
		content, err := g.md.feedHTML(a)
		if err != nil {
			return err
		}

		link := g.cfg.Layout.URL + "/" + a.Slug
		items = append(items, rss.NewItem(a.Title, link, a.Date, content))
	}

	s := g.cfg.Layout
	data, err := rss.NewFeed(s.SiteName, s.URL, s.SubTitle, items).ToXML()
	if err != nil {
		return fmt.Errorf("failed to render rss.xml: %w", err)
	}

	return g.writeFile("rss.xml", data)
}

func (g *Generator) writeSitemap(pages []Page) error {
	items := make([]sitemap.SitemapURL, 0, len(pages))
	for _, p := range pages {
		priority := "0.5"
		if p.IsArticle() {
			priority = "0.8"
		}

		item := sitemap.SitemapURL{
			Loc:      g.cfg.Layout.URL + "/" + p.Slug,
			Priority: priority,
		}

		if !p.Date.IsZero() {
			item.LastMod = p.Date.Format("2006-01-02")
		}
		items = append(items, item)
	}

	data, err := sitemap.NewSitemap(items).ToXML()
	if err != nil {
		return fmt.Errorf("failed to render sitemap.xml: %w", err)
	}

	return g.writeFile("sitemap.xml", data)
}

func (g *Generator) writeComponent(name string, content templ.Component) error {
	path := g.outPath(name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create %s: %w", path, err)
	}

	err = layout.Base(g.cfg.Layout, content).Render(context.Background(), f)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return fmt.Errorf("failed to render %s: %w", path, err)
	}
	return nil
}

func (g *Generator) writeFile(name string, data []byte) error {
	path := g.outPath(name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("failed to write %s: %w", path, err)
	}
	return nil
}

func (g *Generator) outPath(name string) string {
	return filepath.Join(g.cfg.OutDir, filepath.FromSlash(name))
}

// copyStatic copies the static directory into the root of the output
// directory (favicons, web manifest, ...).
func (g *Generator) copyStatic() error {
	return os.CopyFS(g.cfg.OutDir, os.DirFS(g.cfg.StaticDir))
}

// cleanOutput removes the previous output, keeping the output directory itself.
func (g *Generator) cleanOutput() error {
	entries, err := os.ReadDir(g.cfg.OutDir)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, e := range entries {
		if err := os.RemoveAll(g.outPath(e.Name())); err != nil {
			return err
		}
	}
	return nil
}
