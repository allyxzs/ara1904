package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

const version = "1.0.0"

func printResult(res SwapResult) {
	fmt.Printf("%s %g %s · context %s · %d substitutes\n",
		res.Ingredient, res.Qty, res.Unit, res.Context, len(res.Substitutes))
	for i, s := range res.Substitutes {
		fmt.Printf("%d. %-38s use %8.2f %s (ratio x%.2f) · score %d · suits %s · %s\n",
			i+1, s.Name, s.Qty, s.Unit, s.Ratio, s.Score,
			strings.Join(s.Contexts, "/"), s.Note.EN)
	}
	fmt.Printf("known ingredients: %s\n", strings.Join(res.Known, ", "))
}


func main() {
	args := os.Args[1:]
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1904 " + version)
	case "demo":
		fmt.Println("ARA 1904 — Ingredient Substitution Guide (demo, 2026-12-18)")
		res, err := Swap(DemoRequest())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printResult(res)
	case "swap":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1904 swap exemplo/troca.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req SwapRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, "invalid JSON:", err)
			os.Exit(1)
		}
		res, err := Swap(req)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printResult(res)
	case "grafico":
		res, _ := Swap(DemoRequest())
		svg := GraficoSVG(res)
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Println("grafico written to " + args[1])
		} else {
			fmt.Print(svg)
		}
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1904 [demo|swap <file>|grafico [path]|serve|--version]")
		os.Exit(2)
	}
}
