package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestDemoCounts(t *testing.T) {
	r := demoResult()
	if r.Active != 2 || r.Expiring != 1 || r.Expired != 1 { t.Fatalf("counts %+v", r) }
}
func TestEmptyRejected(t *testing.T) { if _, err := analyze(Input{}); err == nil { t.Fatal("expected error") } }
func TestChartDeterministic(t *testing.T) { if chartSVG() != chartSVG() { t.Fatal("chart not deterministic") } }
func TestI18nThreeLanguages(t *testing.T) {
	i := strings.Index(pagina, "const I18N="); j := strings.Index(pagina, ";let lang")
	if i < 0 || j < 0 { t.Fatal("i18n dict not found") }
	var d map[string]map[string]string
	if err := json.Unmarshal([]byte(pagina[i+len("const I18N="):j]), &d); err != nil { t.Fatal(err) }
	if len(d) != 3 || len(d["en"]) != len(d["pt"]) || len(d["en"]) != len(d["es"]) { t.Fatal("i18n keys differ") }
	for k := range d["en"] { if _, ok := d["pt"][k]; !ok { t.Fatal("pt missing "+k) }; if _, ok := d["es"][k]; !ok { t.Fatal("es missing "+k) } }
	if !strings.Contains(pagina, `data-lang="pt"`) || !strings.Contains(pagina, "localStorage") { t.Fatal("selector/preference missing") }
}
func TestReadmesLinked(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f); if err != nil { t.Fatal(err) }
		for _, o := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(b), o) { t.Fatalf("%s missing %s", f, o) }
		}
	}
}
