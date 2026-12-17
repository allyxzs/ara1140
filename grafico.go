package main

import (
	"fmt"
	"html"
	"strings"
)

// ChartSVG renders estimated dose per activity, deterministic byte-for-byte.
func ChartSVG(s Summary) string {
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 520" role="img" aria-label="Estimated sound dose by activity">` + "\n")
	b.WriteString(`<rect width="880" height="520" fill="#120a24"/><text x="40" y="46" font-family="monospace" font-size="23" font-weight="700" fill="#f3efff">ARA 1140 — Estimated dose by activity (% of daily dose)</text>` + "\n")
	b.WriteString(`<text x="40" y="72" font-family="monospace" font-size="13" fill="#b9a8e8">Estimate from user-reported levels (85 dB/8h, 3 dB exchange) — not a measurement</text>` + "\n")
	// scale 0..220% -> x 300..800 ; 100% line
	x100 := 300 + 100.0/220*500
	b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="92" x2="%.1f" y2="452" stroke="#22d3ee" stroke-dasharray="5 5" opacity="0.8"/><text x="%.1f" y="474" font-family="monospace" font-size="13" fill="#67e8f9">100%% daily dose</text>`+"\n", x100, x100, x100-52))
	colors := []string{"#a78bfa", "#22d3ee", "#c084fc", "#38bdf8", "#818cf8", "#67e8f9", "#e879f9"}
	for i, e := range s.Entries {
		y := 104 + i*50
		w := e.DosePct / 220 * 500
		if w > 500 {
			w = 500
		}
		if w < 2 {
			w = 2
		}
		b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="monospace" font-size="15" fill="#e9e2ff">%s</text>`, y+21, html.EscapeString(e.Activity)))
		b.WriteString(fmt.Sprintf(`<rect x="300" y="%d" width="%.1f" height="30" rx="9" fill="%s"/>`, y, w, colors[i%len(colors)]))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="monospace" font-size="15" font-weight="700" fill="#ffffff">%.1f%% · %.0f dB est.</text>`+"\n", 312+w, y+21, e.DosePct, e.EstimatedDb))
	}
	b.WriteString("</svg>\n")
	return b.String()
}
