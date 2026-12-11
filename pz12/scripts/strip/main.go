package main

import (
	"go/format"
	"go/parser"
	"go/token"
	"os"
)

func main() {
	p := "internal/api/notes.gen.go"
	set := token.NewFileSet()
	f, e := parser.ParseFile(set, p, nil, 0)
	if e != nil {
		panic(e)
	}
	out, e := os.Create(p)
	if e != nil {
		panic(e)
	}
	defer out.Close()
	if e = format.Node(out, set, f); e != nil {
		panic(e)
	}
}
