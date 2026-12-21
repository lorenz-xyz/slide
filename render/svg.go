package render

import (
	"fmt"
	"strings"

	"gittea.dev/lorenz-xyz/slide/shared"
)

const cell = 48

func SVG(w shared.World) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" role="img" aria-label="Game board">`, w.Width*cell, w.Height*cell)
	fmt.Fprint(&b, `<rect width="100%" height="100%" fill="#17212b"/>`)
	for y := 0; y < w.Height; y++ {
		for x := 0; x < w.Width; x++ {
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" rx="5" fill="#22313d" stroke="#304452"/>`, x*cell+2, y*cell+2, cell-4, cell-4)
		}
	}
	fmt.Fprintf(&b, `<circle cx="%d" cy="%d" r="15" fill="#7ee0b5" stroke="#d1ffeb" stroke-width="3"/>`, w.Player.X*cell+cell/2, w.Player.Y*cell+cell/2)
	fmt.Fprint(&b, `</svg>`)
	return b.String()
}
