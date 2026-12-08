package generator

import "github.com/brunofjesus/brunojesus/internal/layout"

type Config struct {
	Layout    layout.Settings
	SourceDir string
	OutDir    string
	StaticDir string
}
