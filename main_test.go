package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestDemoScore(t *testing.T) {
	s := analyze(demoInput())
	if s.Score != 52 || s.Done != 4 || s.Flagged != 4 || s.Overdue != 0 {
		t.Fatalf("unexpected summary: %+v", s)
	}
	if len(s.Insights) == 0 { t.Fatal("no insights") }
}
func TestEmptyInput(t *testing.T) {
	s := analyze(Input{})
	if s.Score != 0 || s.Total != 0 { t.Fatalf("empty: %+v", s) }
}
func TestGraficoDeterministic(t *testing.T) {
	if graficoSVG() != graficoSVG() { t.Fatal("grafico not deterministic") }
	data, err := os.ReadFile("assets/grafico.svg")
	if err != nil { t.Fatal(err) }
	if string(data) != graficoSVG() { t.Fatal("assets/grafico.svg differs from command output") }
}
func TestDemoText(t *testing.T) {
	if !strings.Contains(demoText(), "score 52/100") { t.Fatal(demoText()) }
}
func keysOf(block string) map[string]bool {
	re := regexp.MustCompile(`"([a-zA-Z]+)":`)
	out := map[string]bool{}
	for _, m := range re.FindAllStringSubmatch(block, -1) { out[m[1]] = true }
	return out
}
func TestTrilingualPage(t *testing.T) {
	blocks := map[string]string{}
	for _, lg := range []string{"en", "pt", "es"} {
		i := strings.Index(page, lg+": {")
		if i < 0 { t.Fatalf("missing dictionary %s", lg) }
		rest := page[i:]
		j := strings.Index(rest, "}\n")
		if j < 0 { j = strings.Index(rest, "},") }
		blocks[lg] = rest[:j]
	}
	en := keysOf(blocks["en"])
	for _, lg := range []string{"pt", "es"} {
		k := keysOf(blocks[lg])
		if len(k) != len(en) { t.Fatalf("%s keys %d != en %d", lg, len(k), len(en)) }
		for key := range en { if !k[key] { t.Fatalf("%s missing key %s", lg, key) } }
	}
	for _, want := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "ara1592-lang"} {
		if !strings.Contains(page, want) { t.Fatalf("page missing %s", want) }
	}
}
func TestReadmesLinkEachOther(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(f)
		if err != nil { t.Fatal(err) }
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(data), link) { t.Fatalf("%s missing %s", f, link) }
		}
	}
}
