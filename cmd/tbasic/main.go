package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/kiserp/tbasic/internal/interpreter"
	"github.com/kiserp/tbasic/internal/parser"
	"github.com/kiserp/tbasic/internal/persist"
	"github.com/kiserp/tbasic/internal/semantic"
)

func main() {
	if len(os.Args) < 3 || os.Args[1] != "run" {
		fmt.Fprintf(os.Stderr, "Usage: tbasic run <file.tbs>\n")
		os.Exit(1)
	}

	filePath := os.Args[2]
	source, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: reading file: %s\n", err)
		os.Exit(1)
	}

	// Parse
	p := parser.New(string(source))
	prog := p.ParseProgram()
	if len(p.Errors()) > 0 {
		for _, e := range p.Errors() {
			fmt.Fprintf(os.Stderr, "ERROR: %s\n", e)
		}
		os.Exit(1)
	}

	// Semantic analysis
	analyzer := semantic.New()
	analyzer.Analyze(prog)
	if len(analyzer.Errors()) > 0 {
		for _, e := range analyzer.Errors() {
			fmt.Fprintf(os.Stderr, "ERROR: %s\n", e)
		}
		os.Exit(1)
	}

	// SQLite store
	dbDir := filepath.Dir(filePath)
	dbPath := filepath.Join(dbDir, "tbasic.db")
	store, err := persist.NewStore(dbPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: opening database: %s\n", err)
		os.Exit(1)
	}
	defer store.Close()

	// Interpret
	interp := interpreter.New(store, analyzer.TableInfos())
	_, err = interp.Interpret(prog)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %s\n", err)
		os.Exit(1)
	}

	fmt.Print(interp.Output())
}