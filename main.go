package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printSummary(s Summary, lang string) {
	titles := map[string]string{
		"en": "ARA 1140 — Hearing Companion (demo, 2026-12-17)",
		"pt": "ARA 1140 — Companheiro de Audição (demo, 2026-12-17)",
		"es": "ARA 1140 — Compañero de Audición (demo, 2026-12-17)",
	}
	notes := map[string]string{
		"en": "Estimated dose from user-reported levels (85 dB/8h, 3 dB exchange) — not a measurement.",
		"pt": "Dose estimada a partir de níveis informados pelo usuário (85 dB/8h, troca de 3 dB) — não é medição.",
		"es": "Dosis estimada a partir de niveles informados por el usuario (85 dB/8h, intercambio de 3 dB) — no es una medición.",
	}
	fmt.Println(titles[lang])
	fmt.Println(notes[lang])
	for _, e := range s.Entries {
		fmt.Printf("- %s %-22s %5.0f min  %5.1f dB est.  allowed %7.1f min  dose %6.2f%%  share %5.1f%%\n",
			e.Date, e.Activity, e.Minutes, e.EstimatedDb, e.AllowedMinutes, e.DosePct, e.SharePct)
	}
	for _, d := range s.Daily {
		fmt.Printf("  day %s dose %.2f%% (%s)\n", d.Date, d.DosePct, d.Status)
	}
	fmt.Printf("max daily %.2f%% on %s · avg daily %.2f%% · total %.2f%% over %d days · top: %s\n",
		s.MaxDailyDosePct, s.MaxDay, s.AvgDailyDosePct, s.TotalDosePct, s.Days, s.TopActivity)
	fmt.Printf("care checklist %d/%d (%.0f%%) missing %v · alerts %v\n",
		s.Checklist.Done, s.Checklist.Total, s.Checklist.Pct, s.Checklist.Missing, s.Alerts)
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			if args[i+1] == "pt" || args[i+1] == "es" {
				return args[i+1]
			}
		}
	}
	return "en"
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
		fmt.Println("ara1140 1.0.0")
	case "demo":
		entries, care := DemoData()
		s, err := Analyze(entries, care)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "analyze", "analisar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1140 analyze exemplo/rotina.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req analyzeRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := Analyze(req.Entries, req.HearingAidCare)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		entries, care := DemoData()
		s, err := Analyze(entries, care)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if err := os.WriteFile(out, []byte(ChartSVG(s)), 0o644); err != nil {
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
		fmt.Fprintln(os.Stderr, "commands: demo | analyze <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
