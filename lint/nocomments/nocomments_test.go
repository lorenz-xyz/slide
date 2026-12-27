package nocomments_test

import (
	"testing"

	"gittea.dev/lorenz-xyz/slide/lint/nocomments"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAnalyzer(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), nocomments.Analyzer, "example")
}
