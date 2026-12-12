// Command web builds the MyGo site and exports the Gallery's on-demand vectors.
package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/K0itoyuu/fluentui2-mygo/icons"
	"github.com/K0itoyuu/fluentui2-mygo/internal/iconpage"
)

func main() {
	cmd := exec.Command("go", "run", "github.com/egoist/mygo/cmd/mygo@v0.11.1", "build", "-platform", "web", "-max-size", "25")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		log.Fatal(err)
	}
	if err := exportIcons("dist/web"); err != nil {
		log.Fatal(err)
	}
}

// Extract the SVG literals from generated methods without requiring Kotlin
// sources or adding a second copy of the paths to the repository.
func exportIcons(root string) error {
	file, err := parser.ParseFile(token.NewFileSet(), "icons/vectors_gen.go", nil, parser.SkipObjectResolution)
	if err != nil {
		return err
	}
	paths := map[string]string{}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || len(fn.Body.List) != 1 {
			continue
		}
		ret, ok := fn.Body.List[0].(*ast.ReturnStmt)
		if !ok || len(ret.Results) != 1 {
			continue
		}
		call, ok := ret.Results[0].(*ast.CallExpr)
		if !ok || len(call.Args) != 1 {
			continue
		}
		lit, ok := call.Args[0].(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			continue
		}
		path, err := strconv.Unquote(lit.Value)
		if err != nil {
			return err
		}
		paths[fn.Recv.List[0].Type.(*ast.Ident).Name+"."+fn.Name.Name] = path
	}
	if err := os.MkdirAll(filepath.Join(root, "icons"), 0755); err != nil {
		return err
	}
	total := 0
	for style, names := range map[string][]string{"Regular": icons.Regular.Names(), "Filled": icons.Filled.Names()} {
		for start := 0; start < len(names); start += iconpage.Size {
			batch := map[string]string{}
			for _, name := range names[start:min(start+iconpage.Size, len(names))] {
				path := paths[strings.ToLower(style)+"."+name]
				if path == "" {
					return fmt.Errorf("missing %s.%s", style, name)
				}
				batch[name] = path
			}
			var buf bytes.Buffer
			gz := gzip.NewWriter(&buf)
			enc := json.NewEncoder(gz)
			enc.SetEscapeHTML(false)
			if err := enc.Encode(batch); err != nil {
				return err
			}
			if err := gz.Close(); err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(root, iconpage.Path(style, start)), buf.Bytes(), 0644); err != nil {
				return err
			}
			total += buf.Len()
		}
	}
	fmt.Printf("Exported %d icons (%d compressed bytes)\n", len(paths), total)
	license, err := os.ReadFile("icons/LICENSE")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root, "icons/LICENSE.txt"), license, 0644)
}
