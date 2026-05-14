// Package templates embeds the default scaffolding files used by
// `bespoke runtime new` and `bespoke profile new`.
package templates

import "embed"

//go:embed all:data
var FS embed.FS
