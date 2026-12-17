package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	var v map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	if v["ok"] != true || v["agente"] != "ara1024" || v["porta"] != float64(10240) {
		t.Fatalf("bad health: %v", v)
	}
}

func TestDemoAndSimulateAPI(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var c Comparison
	if err := json.Unmarshal(rec.Body.Bytes(), &c); err != nil || len(c.Base.Hours) != 24 {
		t.Fatalf("bad demo: %v %+v", err, c)
	}
	body := strings.NewReader(`{"traffic":90,"industry":60,"biomass":40,"wind_kmh":4,"rain_mm":0,"inversion":true}`)
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/simulate", body))
	var r Result
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &r) != nil || r.AQI24 <= 100 {
		t.Fatalf("bad simulate: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/simulate",
		strings.NewReader(`{"traffic":999}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid scenario should be 400, got %d", rec.Code)
	}
}

func TestPageTrilingual(t *testing.T) {
	html := paginaHTML()
	for _, want := range []string{
		`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		"ara1024-lang", "localStorage", `"en":{`, `"pt":{`, `"es":{`,
		"Air Quality Lab", "Laboratório de Qualidade do Ar", "Laboratorio de Calidad del Aire",
		"document.documentElement.lang",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("page missing %q", want)
		}
	}
	// Same key set in all three dictionaries.
	ref := dicts["en"]
	for _, lang := range []string{"pt", "es"} {
		if len(dicts[lang]) != len(ref) {
			t.Fatalf("%s has %d keys, en has %d", lang, len(dicts[lang]), len(ref))
		}
		for k := range ref {
			if _, ok := dicts[lang][k]; !ok {
				t.Errorf("%s missing key %q", lang, k)
			}
			if dicts[lang][k] == "" {
				t.Errorf("%s key %q empty", lang, k)
			}
		}
	}
	for _, lang := range []string{"en", "pt", "es"} {
		if len(cliDicts[lang]) != len(cliDicts["en"]) {
			t.Errorf("cli dict %s key count differs", lang)
		}
	}
}

func TestReadmesExistAndLink(t *testing.T) {
	files := map[string][]string{
		"README.md":       {"README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png", "assets/grafico.svg"},
		"README.pt-BR.md": {"README.md", "README.es.md", "assets/demo.gif"},
		"README.es.md":    {"README.md", "README.pt-BR.md", "assets/demo.gif"},
	}
	for f, wants := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, w := range wants {
			if !strings.Contains(string(data), w) {
				t.Errorf("%s missing link to %s", f, w)
			}
		}
	}
}
