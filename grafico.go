package main

import (
	"fmt"
	"html"
	"strings"
)

// ChartSVG renders the demo chart, deterministic byte-for-byte.
func ChartSVG() string {
	items := ChartItems()
	max := 0.0
	for _, it := range items {
		if it.Value > max {
			max = it.Value
		}
	}
	if max <= 0 {
		max = 1
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 %d" role="img" aria-label="%s">`+"\n", 120+len(items)*58, chartTitle))
	b.WriteString(fmt.Sprintf(`<rect width="880" height="%d" fill="#0b0f16"/><text x="40" y="46" font-family="monospace" font-size="23" font-weight="700" fill="#f1f5f9">%s</text>`+"\n", 120+len(items)*58, chartTitle))
	for i, it := range items {
		y := 76 + i*58
		w := it.Value / max * 500
		b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="monospace" font-size="15" fill="#cbd5e1">%s</text>`, y+22, html.EscapeString(it.Label)))
		b.WriteString(fmt.Sprintf(`<rect x="300" y="%d" width="%.1f" height="32" rx="9" fill="%s"/>`, y, w, accentColor))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="monospace" font-size="15" font-weight="700" fill="#ffffff">%s</text>`+"\n", 312+w, y+22, html.EscapeString(it.Text)))
	}
	b.WriteString("</svg>\n")
	return b.String()
}
