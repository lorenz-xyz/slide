package nocomments

import (
	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"
)

func init() {
	register.Plugin("nocomments", New)
}

var Analyzer = &analysis.Analyzer{
	Name: "nocomments",
	Doc:  "reports every comment in Go source files",
	Run:  run,
}

type plugin struct{}

func New(any) (register.LinterPlugin, error) {
	return plugin{}, nil
}

func (plugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{Analyzer}, nil
}

func (plugin) GetLoadMode() string {
	return register.LoadModeSyntax
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		for _, group := range file.Comments {
			pass.Reportf(group.Pos(), "comments are not allowed")
		}
	}
	return nil, nil
}
