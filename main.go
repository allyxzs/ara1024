package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

const version = "1.0.0"
const port = 10240

func main() {
	args, lang := extractLang(os.Args[1:])
	if len(args) == 0 {
		usage()
		os.Exit(2)
	}
	var err error
	switch args[0] {
	case "demo":
		printComparison(DemoComparison(), lang, true)
	case "simulate":
		err = cmdSimulate(args[1:], lang)
	case "grafico":
		if len(args) < 2 {
			err = fmt.Errorf("usage: ara1024 grafico <path.svg>")
		} else {
			err = os.WriteFile(args[1], []byte(graficoSVG(DemoComparison())), 0o644)
			if err == nil {
				fmt.Println("grafico:", args[1])
			}
		}
	case "serve":
		err = serve()
	case "--version", "version", "versao":
		fmt.Println("ara1024", version)
	case "help", "--help", "-h":
		usage()
	default:
		usage()
		err = fmt.Errorf("unknown command %q", args[0])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Print(`ARA 1024 — Air Quality Lab / Laboratório de Qualidade do Ar / Laboratorio de Calidad del Aire

Usage:
  ara1024 demo [--lang en|pt|es]          deterministic demo (fixed fictional day)
  ara1024 simulate <scenario.json>        simulate one scenario, or base vs intervention
  ara1024 grafico <path.svg>              deterministic SVG chart of the demo
  ara1024 serve                           web chamber at http://127.0.0.1:10240
  ara1024 --version
`)
}

// extractLang pulls --lang en|pt|es (or --lang=xx) out of the arguments.
func extractLang(args []string) ([]string, string) {
	lang := "en"
	out := []string{}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--lang" && i+1 < len(args) {
			lang = args[i+1]
			i++
		} else if strings.HasPrefix(a, "--lang=") {
			lang = strings.TrimPrefix(a, "--lang=")
		} else {
			out = append(out, a)
		}
	}
	if _, ok := cliDicts[lang]; !ok {
		lang = "en"
	}
	return out, lang
}

func cmdSimulate(args []string, lang string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: ara1024 simulate <scenario.json>")
	}
	data, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	var req Request
	if err := json.Unmarshal(data, &req); err != nil {
		return fmt.Errorf("invalid JSON: %w", err)
	}
	if req.Base != nil && req.Intervention != nil {
		c, err := Compare(*req.Base, *req.Intervention)
		if err != nil {
			return err
		}
		printComparison(c, lang, false)
		return nil
	}
	r, err := Simulate(req.Scenario)
	if err != nil {
		return err
	}
	printResult(r, lang)
	return nil
}

func printResult(r Result, lang string) {
	d := cliDicts[lang]
	name := r.Scenario.Name
	if name == "" {
		name = "scenario"
	}
	fmt.Printf("%s\n", name)
	fmt.Printf("  %s: %.1f µg/m³\n", d["mean"], r.MeanPM25)
	fmt.Printf("  %s: %.1f µg/m³ (%02dh)\n", d["peak"], r.PeakPM25, r.PeakHour)
	fmt.Printf("  %s: %d — %s\n", d["aqi"], r.AQI24, d["cat_"+r.Category])
	fmt.Printf("  %s: %d/24\n", d["hoursAbove"], r.HoursAboveUSG)
}

func printComparison(c Comparison, lang string, demo bool) {
	if demo {
		fmt.Println("ARA 1024 — Air Quality Lab · demo 2026-12-17 (fictional fixed day)")
	}
	printResult(c.Base, lang)
	printResult(c.Intervention, lang)
	fmt.Printf("  %s: %+.1f%% mean PM2.5, %+d AQI, %+.1f%% peak\n",
		cliDicts[lang]["delta"], c.DeltaMeanPct, c.DeltaAQI, c.DeltaPeakPct)
}
