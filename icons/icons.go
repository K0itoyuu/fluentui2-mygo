// Package icons provides the regular and filled Fluent System Icons from Compose.
// Direct calls such as Regular.Home() link only the icons in use. Names lists
// names without paths. Lookup links the entire style and returns nil on a miss.
package icons

import (
	"sync"

	"github.com/egoist/mygo/ui"
)

type glyph struct {
	once sync.Once
	svg  *ui.SVG
}

func (g *glyph) load(paths string) *ui.SVG {
	g.once.Do(func() {
		var err error
		g.svg, err = ParsePaths(paths)
		if err != nil {
			panic(err)
		}
	})
	return g.svg
}

// ParsePaths renders Fluent path elements on their original 24-unit canvas.
func ParsePaths(paths string) (*ui.SVG, error) {
	return ui.ParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="currentColor">` + paths + `</svg>`))
}
