package render

import (
	"fmt"
	"math"
	"strings"

	"gittea.dev/lorenz-xyz/slide/shared"
)

func SVG(w shared.World) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.0f %.0f" role="img" aria-label="Top-down car driving area">`, w.Width, w.Height)
	fmt.Fprintf(&b, `<rect width="%.0f" height="%.0f" fill="#31563f"/>`, w.Width, w.Height)
	for x := 40.0; x < w.Width; x += 80 {
		fmt.Fprintf(&b, `<path d="M %.0f 0 V %.0f" stroke="#fff" stroke-opacity=".035" stroke-width="2"/>`, x, w.Height)
	}
	fmt.Fprintf(&b, `<g transform="translate(%.2f %.2f) rotate(%.2f)">`, w.Car.X, w.Car.Y, w.Car.Heading*180/math.Pi)
	fmt.Fprint(&b, `<path d="M -12 -26 Q -16 -23 -16 -14 L -16 17 Q -16 26 -10 28 L 10 28 Q 16 26 16 17 L 16 -14 Q 16 -23 10 -26 Z" transform="translate(3 4)" fill="#17212b"/>`)
	fmt.Fprint(&b, `<path d="M -12 -26 Q -16 -23 -16 -14 L -16 17 Q -16 26 -10 28 L 10 28 Q 16 26 16 17 L 16 -14 Q 16 -23 10 -26 Z" fill="#e85f4a" stroke="#ffd5c9" stroke-width="2"/>`)
	fmt.Fprint(&b, `<path d="M -11 -13 L -9 -21 L 9 -21 L 11 -13 L 10 -5 L -10 -5 Z" fill="#90d3e8" stroke="#20333d" stroke-width="2"/>`)
	fmt.Fprint(&b, `<path d="M -10 12 L 10 12 L 8 20 L -8 20 Z" fill="#b5dbe3"/>`)
	fmt.Fprint(&b, `</g></svg>`)
	return b.String()
}
