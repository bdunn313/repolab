package template

import "embed"

//go:embed all:templates
var embeddedTemplates embed.FS
