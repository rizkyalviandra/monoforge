// Package templates embeds the monoforge project blueprints.
//
// Layout (slash paths inside FS):
//
//	base/            project root files
//	contracts/       -> packages/contracts
//	infra/           -> infra (skipped with --no-infra)
//	terraform/<cloud>/ -> infra/terraform (only with --cloud)
//	<layer>/<stack>/ -> apps/<layer>
//
// Only *.tmpl files are rendered (delimiters [[ ]]); everything else is
// copied verbatim. A directory containing a file named exactly go.mod is
// excluded by go:embed, so Go templates must ship go.mod.tmpl.
package templates

import "embed"

// FS holds every template. The all: prefix keeps dotfiles (.editorconfig,
// .env.example, ...).
//
//go:embed all:base all:contracts all:infra all:terraform all:api all:web all:mobile
var FS embed.FS
