package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	args := []string{}
	for i := 1; i < len(os.Args); i++ {
		if os.Args[i] == "--lang" { i++; continue }
		args = append(args, os.Args[i])
	}
	if len(args) == 0 { fmt.Println("Usage: ara1512 demo | vault <file.json> | grafico [out.svg] | serve | --version [--lang en|pt|es]"); return }
	switch args[0] {
	case "--version": fmt.Println("ara1512 1.0.0")
	case "serve": if err := serve(); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
	case "grafico":
		if len(args) > 1 { _ = os.WriteFile(args[1], []byte(chartSVG()), 0644) } else { fmt.Print(chartSVG()) }
	case "demo": b, _ := json.MarshalIndent(demoResult(), "", "  "); fmt.Println(string(b))
	case "vault":
		if len(args) < 2 { fmt.Fprintln(os.Stderr, "missing JSON file"); os.Exit(2) }
		raw, err := os.ReadFile(args[1]); if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		var in Input; if err := json.Unmarshal(raw, &in); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		res, err := analyze(in); if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		b, _ := json.MarshalIndent(res, "", "  "); fmt.Println(string(b))
	default: fmt.Fprintln(os.Stderr, "unknown command:", args[0]); os.Exit(2)
	}
}
