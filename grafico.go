package main

import "fmt"

func chartSVG() string {
	r := demoResult(); mx := 1.0
	for _, c := range r.Chart { if c.Value > mx { mx = c.Value } }
	s := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 820 %d"><rect width="820" height="%d" rx="24" fill="#0b0f17"/><text x="24" y="42" font-family="sans-serif" font-size="22" font-weight="bold" fill="#f4f7fb">ARA 1512 — Warranty Vault</text>`, 90+len(r.Chart)*54, 90+len(r.Chart)*54)
	for i, c := range r.Chart {
		y := 70 + i*54; w := int(520 * c.Value / mx)
		s += fmt.Sprintf(`<text x="24" y="%d" font-family="sans-serif" font-size="15" fill="#f4f7fb">%s</text><rect x="210" y="%d" width="%d" height="30" rx="8" fill="#38bdf8"/><text x="%d" y="%d" font-family="sans-serif" font-size="15" fill="#a7b3c4">%g</text>`, y+22, c.Label, y, w, 222+w, y+22, c.Value)
	}
	return s + "</svg>\n"
}
