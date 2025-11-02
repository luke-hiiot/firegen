package scanner

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"

	"github.com/luke-hiiot/firegen/pkg/config"
)

type Scanner struct {
	config *config.Config
	fset   *token.FileSet
}

func NewScanner(cfg *config.Config) *Scanner {
	return &Scanner{
		config: cfg,
		fset:   token.NewFileSet(),
	}
}

// ScanProviders scans for Wire provider functions
func (s *Scanner) ScanProviders(scanDirs []string) ([]ProviderFunction, error) {
	var providers []ProviderFunction

	for _, dir := range scanDirs {
		dirProviders, err := s.scanDirectoryForProviders(dir)
		if err != nil {
			return nil, fmt.Errorf("error scanning directory %s: %w", dir, err)
		}
		providers = append(providers, dirProviders...)
	}

	return providers, nil
}

// scanDirectoryForProviders scans a directory for provider functions
func (s *Scanner) scanDirectoryForProviders(dir string) ([]ProviderFunction, error) {
	var providers []ProviderFunction

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !strings.HasSuffix(path, ".go") {
			return nil
		}

		// Skip test files
		if strings.HasSuffix(path, "_test.go") {
			return nil
		}

		fileProviders, err := s.scanFileForProviders(path)
		if err != nil {
			return fmt.Errorf("error scanning file %s: %w", path, err)
		}

		providers = append(providers, fileProviders...)
		return nil
	})

	return providers, err
}

// scanFileForProviders scans a single file for provider functions
func (s *Scanner) scanFileForProviders(filePath string) ([]ProviderFunction, error) {
	src, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	file, err := parser.ParseFile(s.fset, filePath, src, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	var providers []ProviderFunction
	packageName := file.Name.Name

	// Look for functions with "Provide" prefix or @provider annotation
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}

		if s.isProviderFunction(fn) {
			provider := ProviderFunction{
				FunctionName: fn.Name.Name,
				Package:      packageName,
				FilePath:     filePath,
			}

			// Extract return type
			if fn.Type.Results != nil && len(fn.Type.Results.List) > 0 {
				if expr, ok := fn.Type.Results.List[0].Type.(*ast.StarExpr); ok {
					if ident, ok := expr.X.(*ast.Ident); ok {
						provider.ReturnType = "*" + ident.Name
					}
				} else if ident, ok := fn.Type.Results.List[0].Type.(*ast.Ident); ok {
					provider.ReturnType = ident.Name
				}
			}

			providers = append(providers, provider)
		}
	}

	return providers, nil
}

// isProviderFunction checks if a function is a Wire provider
func (s *Scanner) isProviderFunction(fn *ast.FuncDecl) bool {
	// Check for "Provide" prefix
	if strings.HasPrefix(fn.Name.Name, "Provide") {
		return true
	}

	// Check for "New" prefix (common constructor pattern)
	if strings.HasPrefix(fn.Name.Name, "New") {
		return true
	}

	// Check for @provider annotation in comments
	if fn.Doc != nil {
		for _, comment := range fn.Doc.List {
			if strings.Contains(comment.Text, "@provider") {
				return true
			}
		}
	}

	return false
}