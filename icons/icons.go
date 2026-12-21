// Package icons holds the project's icon, for the programs built here that
// show it. The library itself does not import it.
package icons

import (
	_ "embed"

	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

//go:embed kvit-term.svg
var kvitTerm string

// ppi draws one unit of the drawing to one pixel of the picture.
const ppi = 72

// Draw is the project's icon, kvit-term.svg, as a square picture of each of
// these sizes in pixels.
func Draw(sizes ...int) ([]*unison.Image, error) {
	svg, err := unison.NewSVGFromContentString(kvitTerm)
	if err != nil {
		return nil, err
	}
	images := make([]*unison.Image, 0, len(sizes))
	for _, size := range sizes {
		img, err := unison.NewImageFromDrawing(size, size, ppi, func(c *unison.Canvas) {
			svg.DrawInRect(c, geom.NewRect(0, 0, float32(size), float32(size)), nil, nil)
		})
		if err != nil {
			return nil, err
		}
		images = append(images, img)
	}
	return images, nil
}
