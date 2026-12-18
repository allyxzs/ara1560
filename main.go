package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
		}
	}
	return "en"
}

func printResult(r Result, lang string) {
	fmt.Printf("ARA %d — %s (demo, 2026-12-18)\n", agentNum, titles[lang])
	for _, it := range r.Items {
		fmt.Printf("- %-34s %-12s %s\n", it.Label, it.TagKey, it.Value)
	}
	fmt.Println(r.Summary)
	for _, k := range r.KPIs {
		fmt.Printf("%s: %s\n", k.LabelKey, k.Value)
	}
	if r.Document != "" {
		fmt.Println(r.Document)
	}
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Printf("ara%d 1.0.0\n", agentNum)
	case "demo":
		r, err := DemoResult()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printResult(r, lang)
	case mainCmd:
		if len(args) < 2 {
			fmt.Fprintf(os.Stderr, "usage: ara%d %s %s\n", agentNum, mainCmd, examplePath)
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		r, err := AnalyzeJSON(raw)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printResult(r, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "commands: demo | %s <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]\n", mainCmd)
		os.Exit(2)
	}
	_ = json.Marshal
}
