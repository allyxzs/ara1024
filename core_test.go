package main

import "testing"

func TestAQIBreakpoints(t *testing.T) {
	cases := []struct {
		pm  float64
		aqi int
		cat string
	}{
		{0, 0, "good"}, {9.0, 50, "good"}, {9.1, 51, "moderate"},
		{35.4, 100, "moderate"}, {35.5, 101, "usg"}, {55.4, 150, "usg"},
		{55.5, 151, "unhealthy"}, {125.4, 200, "unhealthy"},
		{225.4, 300, "very_unhealthy"}, {500.4, 500, "hazardous"},
		{900, 500, "hazardous"},
	}
	for _, c := range cases {
		aqi, cat := AQI(c.pm)
		if aqi != c.aqi || cat != c.cat {
			t.Errorf("AQI(%g) = %d,%s; want %d,%s", c.pm, aqi, cat, c.aqi, c.cat)
		}
	}
}

func TestSimulateDeterministic24h(t *testing.T) {
	s := Scenario{Traffic: 70, Industry: 45, Biomass: 55, WindKmh: 6, Inversion: true}
	a, err := Simulate(s)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Simulate(s)
	if len(a.Hours) != 24 || a.MeanPM25 != b.MeanPM25 || a.PeakPM25 != b.PeakPM25 {
		t.Fatalf("not deterministic/24h: %+v vs %+v", a, b)
	}
	if a.PeakPM25 < a.MeanPM25 || a.AQI24 <= 0 {
		t.Fatalf("implausible result: %+v", a)
	}
}

func TestWindRainInversionEffects(t *testing.T) {
	base := Scenario{Traffic: 70, Industry: 45, Biomass: 55, WindKmh: 6}
	clean := base
	clean.WindKmh, clean.RainMM = 40, 20
	trapped := base
	trapped.Inversion = true
	rb, _ := Simulate(base)
	rc, _ := Simulate(clean)
	rt, _ := Simulate(trapped)
	if !(rc.MeanPM25 < rb.MeanPM25 && rb.MeanPM25 < rt.MeanPM25) {
		t.Fatalf("expected clean < base < trapped, got %.1f %.1f %.1f", rc.MeanPM25, rb.MeanPM25, rt.MeanPM25)
	}
}

func TestZeroEmissionsIsBackground(t *testing.T) {
	r, err := Simulate(Scenario{WindKmh: 10})
	if err != nil {
		t.Fatal(err)
	}
	if r.MeanPM25 != 4.0 || r.Category != "good" {
		t.Fatalf("zero emissions should sit at background, got %+v", r)
	}
}

func TestValidation(t *testing.T) {
	for _, s := range []Scenario{
		{Traffic: 101}, {Industry: -1}, {Biomass: 200},
		{WindKmh: 121}, {RainMM: -5}, {RainMM: 201},
	} {
		if _, err := Simulate(s); err == nil {
			t.Errorf("expected error for %+v", s)
		}
	}
}

func TestDemoComparisonImproves(t *testing.T) {
	c := DemoComparison()
	if c.DeltaMeanPct >= 0 || c.DeltaAQI >= 0 || c.Intervention.MeanPM25 >= c.Base.MeanPM25 {
		t.Fatalf("intervention should improve air: %+v", c)
	}
	if c.Base.Category == "" || c.Intervention.HoursAboveUSG > c.Base.HoursAboveUSG {
		t.Fatalf("implausible demo: %+v", c)
	}
}

func TestGraficoDeterministic(t *testing.T) {
	a, b := graficoSVG(DemoComparison()), graficoSVG(DemoComparison())
	if a != b || len(a) < 500 {
		t.Fatal("grafico not deterministic")
	}
}
