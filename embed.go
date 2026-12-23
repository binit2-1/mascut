// Package mascut holds files embedded into the binary: vendored runtime
// files, fonts, themes, caption styles and skill-pack templates.
package mascut

import "embed"

//go:embed assets/vendor assets/fonts assets/renderer assets/characters assets/sounds themes templates
var Files embed.FS
