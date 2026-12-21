package render

import (
	"strings"
	"testing"

	"gittea.dev/lorenz-xyz/slide/shared"
)

func TestSVGContainsWorldAndCar(t *testing.T) {
	world := shared.New().Snapshot()
	got := SVG(world)
	for _, want := range []string{`viewBox="0 0 960 600"`, `aria-label="Top-down car driving area"`, `fill="#31563f"`, `fill="#e85f4a"`} {
		if !strings.Contains(got, want) {
			t.Errorf("SVG missing %q", want)
		}
	}
	if !strings.HasSuffix(got, `</g></svg>`) {
		t.Fatalf("SVG has unexpected ending: %s", got[len(got)-min(len(got), 80):])
	}
}
