//go:build !cgo

package apexast

import "os"

type Parser struct{}

type IncrementalTree struct{}

func (t *IncrementalTree) Close() {}

func (t *IncrementalTree) VisitTokens(func(int, int)) {}

// Nodes returns nothing without the native parser.
func (t *IncrementalTree) Nodes(string) []ASTNode { return nil }

func (p *Parser) ParseSourceIncremental(path, source string, previous *IncrementalTree) (File, *IncrementalTree) {
	return p.ParseSource(path, source), nil
}

func NewParser() *Parser {
	return &Parser{}
}

// Close is a no-op when CGO is unavailable because there is no native parser.
func (p *Parser) Close() {}

// OpenParsersForTesting returns zero when CGO is unavailable.
func OpenParsersForTesting() int64 { return 0 }

func (p *Parser) ParseFile(path string) (File, error) {
	if _, err := os.ReadFile(path); err != nil {
		return File{}, err
	}
	return p.ParseSource(path, ""), nil
}

func (p *Parser) ParseFileAST(path string) (ASTFile, error) {
	if _, err := os.ReadFile(path); err != nil {
		return ASTFile{}, err
	}
	return p.ParseSourceAST(path, ""), nil
}

func (p *Parser) ParseSource(path, source string) File {
	return File{
		Path: path,
		Kind: FileKindUnknown,
		Diagnostics: []Diagnostic{{
			Severity: Error,
			Code:     "APEXPARSECGO",
			Message:  "apex parser requires CGO because it uses the generated tree-sitter Apex parser",
			File:     path,
		}},
	}
}

func (p *Parser) ParseSourceAST(path, source string) ASTFile {
	return ASTFile{
		Path: path,
		Diagnostics: []Diagnostic{{
			Severity: Error,
			Code:     "APEXPARSECGO",
			Message:  "apex parser requires CGO because it uses the generated tree-sitter Apex parser",
			File:     path,
		}},
	}
}
