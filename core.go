package main

import (
	"fmt"
	"math"
)

// Scenario describes one air-quality what-if: emission intensities
// (0–100, relative units), weather and a thermal-inversion flag.
type Scenario struct {
	Name      string  `json:"name"`
	Traffic   float64 `json:"traffic"`
	Industry  float64 `json:"industry"`
	Biomass   float64 `json:"biomass"`
	WindKmh   float64 `json:"wind_kmh"`
	RainMM    float64 `json:"rain_mm"`
	Inversion bool    `json:"inversion"`
}

// Hour is one simulated hour of PM2.5 concentration.
type Hour struct {
	Hour int     `json:"hour"`
	PM25 float64 `json:"pm25_ug_m3"`
	AQI  int     `json:"aqi"`
}

// Result is the full 24 h simulation of one scenario.
type Result struct {
	Scenario      Scenario `json:"scenario"`
	Hours         []Hour   `json:"hours"`
	MeanPM25      float64  `json:"mean_pm25_ug_m3"`
	PeakPM25      float64  `json:"peak_pm25_ug_m3"`
	PeakHour      int      `json:"peak_hour"`
	AQI24         int      `json:"aqi_24h"`
	Category      string   `json:"category"`
	PeakAQI       int      `json:"peak_aqi"`
	HoursAboveUSG int      `json:"hours_above_35_4"`
}

// Comparison contrasts a baseline with an intervention scenario.
type Comparison struct {
	Base         Result  `json:"base"`
	Intervention Result  `json:"intervention"`
	DeltaMeanPct float64 `json:"delta_mean_pm25_pct"`
	DeltaAQI     int     `json:"delta_aqi_24h"`
	DeltaPeakPct float64 `json:"delta_peak_pm25_pct"`
}

// Request is the input accepted by the CLI and POST /api/simulate:
// either a single scenario or a base/intervention pair.
type Request struct {
	Scenario
	Base         *Scenario `json:"base,omitempty"`
	Intervention *Scenario `json:"intervention,omitempty"`
}

func (s Scenario) validate() error {
	for name, v := range map[string]float64{
		"traffic": s.Traffic, "industry": s.Industry, "biomass": s.Biomass,
	} {
		if v < 0 || v > 100 {
			return fmt.Errorf("%s must be between 0 and 100 (got %g)", name, v)
		}
	}
	if s.WindKmh < 0 || s.WindKmh > 120 {
		return fmt.Errorf("wind_kmh must be between 0 and 120 (got %g)", s.WindKmh)
	}
	if s.RainMM < 0 || s.RainMM > 200 {
		return fmt.Errorf("rain_mm must be between 0 and 200 (got %g)", s.RainMM)
	}
	return nil
}

func gauss(h, center, width float64) float64 {
	d := (h - center) / width
	return math.Exp(-d * d)
}

// diurnalFactor scales each source by hour of day: traffic peaks at the
// morning/evening rush, industry runs flat through the working day and
// biomass burning rises in the evening.
func trafficFactor(h float64) float64 {
	return 0.18 + 0.95*gauss(h, 8, 1.6) + 1.0*gauss(h, 18, 1.9) + 0.35*gauss(h, 13, 3.5)
}
func industryFactor(h float64) float64 {
	if h >= 6 && h <= 18 {
		return 1.0
	}
	if h > 18 && h < 22 {
		return 0.75
	}
	return 0.55
}
func biomassFactor(h float64) float64 {
	return 0.25 + 1.05*gauss(h, 20.5, 2.6) + 0.4*gauss(h, 7, 2.0)
}

// inversionFactor: a thermal inversion caps the mixing layer, trapping
// pollutants most strongly overnight and in the early morning.
func inversionFactor(h float64, inversion bool) float64 {
	if !inversion {
		return 1.0
	}
	if h <= 9 || h >= 21 {
		return 1.65
	}
	if h <= 12 {
		return 1.3
	}
	return 1.12
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

// Simulate runs the deterministic 24 h PM2.5 model.
//
//	PM2.5(h) = background + k · emission(h) / dispersion · washout · inversion(h)
//
// emission(h) is the weighted, diurnally-modulated source mix;
// dispersion grows with wind; rain washes particles out. Educational
// model with relative emission units — not a forecast and not a
// substitute for official monitoring.
func Simulate(s Scenario) (Result, error) {
	if err := s.validate(); err != nil {
		return Result{}, err
	}
	const background = 4.0 // µg/m³ regional background
	const k = 0.55
	dispersion := 0.35 + math.Min(s.WindKmh, 60)/40.0
	washout := 1.0 / (1.0 + s.RainMM*0.06)

	r := Result{Scenario: s}
	sum := 0.0
	for h := 0; h < 24; h++ {
		hf := float64(h)
		emission := 0.45*s.Traffic*trafficFactor(hf) +
			0.35*s.Industry*industryFactor(hf) +
			0.20*s.Biomass*biomassFactor(hf)
		pm := background + k*emission/dispersion*washout*inversionFactor(hf, s.Inversion)
		pm = round1(pm)
		aqi, _ := AQI(pm)
		r.Hours = append(r.Hours, Hour{Hour: h, PM25: pm, AQI: aqi})
		sum += pm
		if pm > r.PeakPM25 {
			r.PeakPM25, r.PeakHour, r.PeakAQI = pm, h, aqi
		}
		if pm > 35.4 {
			r.HoursAboveUSG++
		}
	}
	r.MeanPM25 = round1(sum / 24)
	r.AQI24, r.Category = AQI(r.MeanPM25)
	return r, nil
}

// aqiBreakpoint is one row of the US EPA PM2.5 AQI table (2024 revision).
type aqiBreakpoint struct {
	concLo, concHi float64
	aqiLo, aqiHi   int
	category       string
}

var pm25Breakpoints = []aqiBreakpoint{
	{0.0, 9.0, 0, 50, "good"},
	{9.1, 35.4, 51, 100, "moderate"},
	{35.5, 55.4, 101, 150, "usg"},
	{55.5, 125.4, 151, 200, "unhealthy"},
	{125.5, 225.4, 201, 300, "very_unhealthy"},
	{225.5, 325.4, 301, 400, "hazardous"},
	{325.5, 500.4, 401, 500, "hazardous"},
}

// AQI converts a PM2.5 concentration (µg/m³) to the EPA Air Quality
// Index by linear interpolation inside its breakpoint band, capped at 500.
func AQI(pm25 float64) (int, string) {
	if pm25 <= 0 {
		return 0, "good"
	}
	for _, b := range pm25Breakpoints {
		if pm25 <= b.concHi {
			v := float64(b.aqiHi-b.aqiLo)/(b.concHi-b.concLo)*(pm25-b.concLo) + float64(b.aqiLo)
			return int(math.Round(v)), b.category
		}
	}
	return 500, "hazardous"
}

// Compare simulates base and intervention and reports the deltas.
func Compare(base, intervention Scenario) (Comparison, error) {
	b, err := Simulate(base)
	if err != nil {
		return Comparison{}, fmt.Errorf("base: %w", err)
	}
	i, err := Simulate(intervention)
	if err != nil {
		return Comparison{}, fmt.Errorf("intervention: %w", err)
	}
	pct := func(from, to float64) float64 {
		if from == 0 {
			return 0
		}
		return round1((to - from) / from * 100)
	}
	return Comparison{
		Base: b, Intervention: i,
		DeltaMeanPct: pct(b.MeanPM25, i.MeanPM25),
		DeltaAQI:     i.AQI24 - b.AQI24,
		DeltaPeakPct: pct(b.PeakPM25, i.PeakPM25),
	}, nil
}

// DemoComparison is the fixed, fictional demo: a winter weekday under a
// thermal inversion versus the same day with traffic and biomass cuts.
func DemoComparison() Comparison {
	base := Scenario{Name: "Winter weekday, thermal inversion", Traffic: 70, Industry: 45, Biomass: 55, WindKmh: 6, RainMM: 0, Inversion: true}
	interv := Scenario{Name: "Same day: traffic −40%, biomass −60%", Traffic: 42, Industry: 45, Biomass: 22, WindKmh: 6, RainMM: 0, Inversion: true}
	c, err := Compare(base, interv)
	if err != nil {
		panic(err)
	}
	return c
}
