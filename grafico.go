package main

import (
	"fmt"
	"math"
	"strings"
)

// graficoSVG renders the demo comparison as a deterministic dark SVG:
// base curve in amber, intervention in electric blue, 35.4 threshold dashed.
func graficoSVG(c Comparison) string {
	const W, H = 900, 460
	const padL, padR, padT, padB = 64, 24, 64, 48
	maxY := 60.0
	for _, r := range []Result{c.Base, c.Intervention} {
		if r.PeakPM25 > maxY {
			maxY = math.Ceil(r.PeakPM25/20) * 20
		}
	}
	x := func(h int) float64 { return padL + float64(W-padL-padR)*float64(h)/23 }
	y := func(v float64) float64 { return H - padB - float64(H-padT-padB)*v/maxY }

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", W, H, W, H)
	b.WriteString(`<rect width="900" height="460" fill="#050b16"/>` + "\n")
	b.WriteString(`<text x="64" y="36" font-family="system-ui,sans-serif" font-size="21" font-weight="700" fill="#e6f2ff">ARA 1024 — Air Quality Lab · PM2.5 over 24 h (µg/m³)</text>` + "\n")
	for v := 0.0; v <= maxY; v += 20 {
		fmt.Fprintf(&b, `<line x1="%d" y1="%.1f" x2="%d" y2="%.1f" stroke="rgba(143,179,217,.25)"/>`+"\n", padL, y(v), W-padR, y(v))
		fmt.Fprintf(&b, `<text x="18" y="%.1f" font-family="system-ui,sans-serif" font-size="14" fill="#8fb3d9">%.0f</text>`+"\n", y(v)+5, v)
	}
	for h := 0; h < 24; h += 4 {
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" font-family="system-ui,sans-serif" font-size="14" fill="#8fb3d9">%dh</text>`+"\n", x(h)-10, H-16, h)
	}
	fmt.Fprintf(&b, `<line x1="%d" y1="%.1f" x2="%d" y2="%.1f" stroke="#fbbf24" stroke-dasharray="8 7"/>`+"\n", padL, y(35.4), W-padR, y(35.4))
	fmt.Fprintf(&b, `<text x="%d" y="%.1f" font-family="system-ui,sans-serif" font-size="14" fill="#fbbf24">35.4 µg/m³</text>`+"\n", padL+8, y(35.4)-8)

	area := func(r Result) string {
		var p strings.Builder
		fmt.Fprintf(&p, "M%.1f,%.1f", x(0), y(r.Hours[0].PM25))
		for _, hr := range r.Hours[1:] {
			fmt.Fprintf(&p, " L%.1f,%.1f", x(hr.Hour), y(hr.PM25))
		}
		return p.String()
	}
	fmt.Fprintf(&b, `<path d="%s L%.1f,%.1f L%.1f,%.1f Z" fill="rgba(56,189,248,.20)"/>`+"\n",
		area(c.Intervention), x(23), y(0), x(0), y(0))
	fmt.Fprintf(&b, `<path d="%s" fill="none" stroke="#f59e0b" stroke-width="3" stroke-linejoin="round"/>`+"\n", area(c.Base))
	fmt.Fprintf(&b, `<path d="%s" fill="none" stroke="#38bdf8" stroke-width="3.5" stroke-linejoin="round"/>`+"\n", area(c.Intervention))
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="6" fill="#ffffff" stroke="#38bdf8" stroke-width="3"/>`+"\n",
		x(c.Intervention.PeakHour), y(c.Intervention.PeakPM25))
	fmt.Fprintf(&b, `<text x="64" y="%d" font-family="system-ui,sans-serif" font-size="15" fill="#f59e0b">— base: mean %.1f µg/m³ · AQI %d</text>`+"\n",
		H-16, c.Base.MeanPM25, c.Base.AQI24)
	fmt.Fprintf(&b, `<text x="430" y="%d" font-family="system-ui,sans-serif" font-size="15" fill="#38bdf8">— intervention: mean %.1f µg/m³ · AQI %d (%+.1f%%)</text>`+"\n",
		H-16, c.Intervention.MeanPM25, c.Intervention.AQI24, c.DeltaMeanPct)
	b.WriteString("</svg>\n")
	return b.String()
}
