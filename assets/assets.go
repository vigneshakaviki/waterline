// Package assets embeds static resources into the binary so the compiled
// waterline executable has no runtime file dependencies to go missing.
package assets

import _ "embed"

//go:embed icon.png
var IconPNG []byte
