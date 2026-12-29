package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"log"
	"os"
	"path"
	"strings"

	"github.com/doomclouds/luming-replay/tools/internal/project"
)

func main() {
	if len(os.Args) == 2 {
		if err := runCheck(os.Args[1], os.Stdin); err != nil {
			log.New(os.Stderr, "", 0).Print(err)
			os.Exit(1)
		}
		return
	}
	if len(os.Args) != 1 {
		log.New(os.Stderr, "", 0).Print("expected graph, coverage or no arguments")
		os.Exit(2)
	}
	if !checkSources(os.DirFS("."), os.Stderr) {
		os.Exit(1)
	}
}

func runCheck(mode string, input io.Reader) error {
	switch mode {
	case "graph":
		return checkGraph(input)
	case "coverage":
		root, err := os.Getwd()
		if err != nil {
			return err
		}
		return checkCoverage(os.DirFS(root), root, input)
	default:
		return fmt.Errorf("unknown projectlint mode %q", mode)
	}
}

func sourceRoots() []string {
	return []string{"cmd", "internal", "tests", "tools"}
}

func checkSources(root fs.FS, diagnostics io.Writer) bool {
	report := log.New(diagnostics, "", 0)
	count := 0
	valid := true
	visit := func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err = validateSourceEntry(name, entry); err != nil {
			return err
		}
		if entry.IsDir() || path.Ext(name) != ".go" {
			return nil
		}
		count++
		if !checkFile(root, name, report) {
			valid = false
		}
		return nil
	}
	for _, directory := range sourceRoots() {
		if err := fs.WalkDir(root, directory, visit); err != nil {
			report.Print(err)
			valid = false
		}
	}
	if count == 0 {
		report.Print("projectlint: no Go source files found")
		return false
	}
	return checkEntrypoints(root, report) && valid
}

func validateSourceEntry(name string, entry fs.DirEntry) error {
	if entry.Type()&fs.ModeSymlink != 0 {
		return fmt.Errorf("%s: symbolic links are not allowed in source trees", name)
	}
	if path.Dir(name) == path.Dir(catalogFile) && path.Ext(name) == ".json" && !entry.Type().IsRegular() {
		return fmt.Errorf("%s: embedded catalog must be a regular file", name)
	}
	return nil
}

func checkEntrypoints(root fs.FS, report *log.Logger) bool {
	valid := true
	for _, entry := range project.Entries() {
		if _, err := fs.Stat(root, entry+"/main.go"); err != nil {
			report.Print(err)
			valid = false
		}
	}
	return valid
}

const catalogFile = "internal/locales/locale.go"

func checkFile(root fs.FS, name string, report *log.Logger) bool {
	source, err := fs.ReadFile(root, name)
	if err != nil {
		report.Print(err)
		return false
	}
	positions := token.NewFileSet()
	file, err := parser.ParseFile(positions, name, source, parser.ParseComments)
	if err != nil {
		report.Print(err)
		return false
	}
	if strings.HasPrefix(name, "cmd/") && path.Base(name) == "main.go" && file.Name.Name != "main" {
		report.Printf("%s: entry must be package main", name)
		return false
	}
	valid := checkArchitecture(name, positions, file, report)
	return checkComments(positions, file, source, report) && valid
}

func checkComments(positions *token.FileSet, file *ast.File, source []byte, report *log.Logger) bool {
	name := positions.PositionFor(file.Package, false).Filename
	if name == catalogFile && validCatalogEmbed(positions, file, source) {
		return true
	}
	for _, group := range file.Comments {
		for _, comment := range group.List {
			position := positions.PositionFor(comment.Pos(), false)
			report.Printf("%s: Go comments are prohibited", position)
		}
	}
	if name == catalogFile {
		report.Printf("%s: expected a single catalog embed declaration", name)
		return false
	}
	return len(file.Comments) == 0
}

func validCatalogEmbed(set *token.FileSet, file *ast.File, source []byte) bool {
	if file.Name.Name != "locales" || len(file.Comments) != 1 || len(file.Comments[0].List) != 1 {
		return false
	}
	if !catalogImports(file) || !catalogNames(file) {
		return false
	}
	for _, node := range file.Decls {
		decl, ok := node.(*ast.GenDecl)
		if !ok || decl.Tok != token.VAR || decl.Doc != file.Comments[0] {
			continue
		}
		return exactCatalogDeclaration(set, decl, source)
	}
	return false
}

func exactCatalogDeclaration(set *token.FileSet, decl *ast.GenDecl, source []byte) bool {
	start := set.PositionFor(decl.Doc.Pos(), false).Offset
	end := set.PositionFor(decl.End(), false).Offset
	if start > 0 && source[start-1] != '\n' || end < len(source) && source[end] != '\n' {
		return false
	}
	return bytes.Equal(source[start:end], []byte("//go:embed *.json\nvar files embed.FS"))
}

func catalogImports(file *ast.File) bool {
	found := false
	for _, spec := range file.Imports {
		if spec.Name != nil {
			return false
		}
		if spec.Path.Value == `"embed"` {
			if found {
				return false
			}
			found = true
		}
	}
	return found
}

func catalogNames(file *ast.File) bool {
	count := 0
	check := func(name *ast.Ident) {
		if name.Name == "files" || name.Name == "embed" {
			count++
		}
	}
	ast.Inspect(file, func(node ast.Node) bool {
		switch decl := node.(type) {
		case *ast.FuncDecl:
			if decl.Recv == nil {
				check(decl.Name)
			}
		case *ast.TypeSpec:
			check(decl.Name)
		case *ast.ValueSpec:
			for _, name := range decl.Names {
				check(name)
			}
		default:
			return true
		}
		return false
	})
	return count == 1
}
