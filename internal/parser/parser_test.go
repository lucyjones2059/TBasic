package parser

import (
	"fmt"
	"testing"
)

func TestParserSimple(t *testing.T) {
	input := `x = 5 + 3
y = "hello"
LIST y
`
	p := New(input)
	prog := p.ParseProgram()
	if len(p.Errors()) > 0 {
		for _, e := range p.Errors() {
			t.Logf("Error: %s", e)
		}
	}
	t.Logf("Program: %s", prog.String())
	fmt.Printf("PROGRAM: %s\n", prog.String())
	fmt.Printf("ERRORS: %v\n", p.Errors())
}