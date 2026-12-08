package main

import (
	"log"

	"github.com/brunofjesus/brunojesus/internal/generator"
	"github.com/brunofjesus/brunojesus/internal/layout"
)

var layoutSettings = layout.Settings{
	SiteName: "Bruno Jesus",
	SubTitle: "Yet another boring minimalist developer",
	HeaderLinks: []layout.Link{
		{Name: "Home", Href: "/"},
		{Name: "Blog", Href: "/articles"},
		{Name: "CV", Href: "/cv"},
		{Name: "Links", Href: "/links"},
	},
	URL: "https://brunojesus.pt",
	SEO: layout.SEO{
		SiteTitle:       "Bruno Jesus | Software Developer",
		SiteDescription: "Official site of Bruno Jesus, a Software Developer from Portugal.",
		SchemaOrg: layout.NewSchemaOrg(
			"Bruno Jesus",
			"https://brunojesus.pt",
			"Software Developer",
			[]string{
				"Software Development",
				"Web Development",
				"Go",
				"Java",
				"JavaScript",
				"Linux",
				"Open Source",
			},
			[]string{
				"https://github.com/brunofjesus",
				"https://www.linkedin.com/in/bruno-jesus-0ab943a9",
			},
		),
	},
}

func main() {
	g := generator.New(generator.Config{
		Layout:    layoutSettings,
		SourceDir: "data",
		OutDir:    "gen",
		StaticDir: "static",
	})

	if err := g.Run(); err != nil {
		log.Fatalf("error generating site: %v", err)
	}
}
