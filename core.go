package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"
)

const refDate = "2026-12-18"
const demoJSON = `{"reference_date": "2026-12-18", "items": [{"product": "Notebook Pro 14", "brand": "ExampleTech", "purchase": "2025-06-10", "warranty_months": 24, "serial": "NB-001"}, {"product": "Washer W9", "brand": "ExampleHome", "purchase": "2024-12-28", "warranty_months": 24, "serial": "WS-778"}, {"product": "Phone P12", "brand": "ExampleMobile", "purchase": "2024-01-15", "warranty_months": 12, "serial": "PH-310"}, {"product": "Fridge F4", "brand": "ExampleHome", "purchase": "2026-03-01", "warranty_months": 36, "serial": "FR-552"}]}`

type Item struct {
	Product string `json:"product"`
	Brand   string `json:"brand"`
	Purchase string `json:"purchase"`
	Months  int    `json:"warranty_months"`
	Serial  string `json:"serial"`
}
type Input struct {
	ReferenceDate string `json:"reference_date"`
	Items         []Item `json:"items"`
}
type Metric struct { Label string `json:"label"`; Value string `json:"value"` }
type ChartItem struct { Label string `json:"label"`; Value float64 `json:"value"` }
type Result struct {
	Agente string `json:"agente"`; ReferenceDate string `json:"reference_date"`
	Active int `json:"active"`; Expiring int `json:"expiring"`; Expired int `json:"expired"`
	Metrics []Metric `json:"metrics"`; Rows []string `json:"rows"`; Notes []string `json:"notes"`
	Chart []ChartItem `json:"chart"`; Input Input `json:"input"`
}

func analyze(in Input) (Result, error) {
	if len(in.Items) == 0 { return Result{}, fmt.Errorf("input needs a non-empty items list") }
	ref, err := time.Parse("2006-01-02", refDate); if err != nil { return Result{}, err }
	type row struct { text string; days int }
	var rows []row; active, expiring, expired := 0, 0, 0
	for _, it := range in.Items {
		p, err := time.Parse("2006-01-02", it.Purchase); if err != nil { return Result{}, fmt.Errorf("bad purchase date %q", it.Purchase) }
		expiry := p.AddDate(0, it.Months, 0)
		days := int(expiry.Sub(ref).Hours() / 24)
		status := "active"
		if days < 0 { status = "expired"; expired++ } else if days <= 60 { status = "expiring soon"; expiring++ } else { active++ }
		rows = append(rows, row{fmt.Sprintf("%s (%s) · serial %s · bought %s · warranty until %s · %d days · %s", it.Product, it.Brand, it.Serial, it.Purchase, expiry.Format("2006-01-02"), days, status), days})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].days < rows[j].days })
	out := Result{Agente: "ara1512", ReferenceDate: refDate, Active: active, Expiring: expiring, Expired: expired, Input: in,
		Metrics: []Metric{{"active", fmt.Sprint(active)}, {"expiring ≤60d", fmt.Sprint(expiring)}, {"expired", fmt.Sprint(expired)}},
		Notes: []string{"Keep invoice and serial number with each card; photograph the receipt before it fades.",
			"General information only — not legal advice; warranty terms vary by country, seller and contract."},
		Chart: []ChartItem{{"active", float64(active)}, {"expiring", float64(expiring)}, {"expired", float64(expired)}}}
	for _, r := range rows { out.Rows = append(out.Rows, r.text) }
	return out, nil
}
func demoInput() Input { var in Input; _ = json.Unmarshal([]byte(demoJSON), &in); return in }
func demoResult() Result { r, _ := analyze(demoInput()); return r }
