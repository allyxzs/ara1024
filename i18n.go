package main

// UI dictionaries. Every language must carry exactly the same key set;
// web_test.go enforces it. English is the default.
var dicts = map[string]map[string]string{
	"en": {
		"title": "ARA 1024 — Air Quality Lab", "tagline": "A dark chamber for what-if air: emissions, wind and rain in, a 24-hour PM2.5 curve out.",
		"aqi24": "AQI · 24 h mean", "peak": "Peak PM2.5", "mean": "Mean PM2.5", "hoursAbove": "Hours above 35.4 µg/m³",
		"traffic": "Traffic emissions", "industry": "Industry emissions", "biomass": "Biomass burning",
		"wind": "Wind (km/h)", "rain": "Rain (mm/day)", "inversion": "Thermal inversion",
		"on": "on", "off": "off", "simulate": "Simulate", "setBaseline": "Pin as baseline", "clearBaseline": "Clear baseline",
		"baseline": "Baseline", "current": "Current scenario", "deltaMean": "Mean PM2.5 change", "deltaAqi": "AQI change",
		"presets": "Presets", "presetRush": "Rush-hour city", "presetRain": "Rainy front", "presetInversion": "Inversion night", "presetClean": "Clean-air day",
		"curveTitle": "PM2.5 over 24 hours (µg/m³)", "threshold": "35.4 — start of “unhealthy for sensitive groups”",
		"cat_good": "Good", "cat_moderate": "Moderate", "cat_usg": "Unhealthy for sensitive groups",
		"cat_unhealthy": "Unhealthy", "cat_very_unhealthy": "Very unhealthy", "cat_hazardous": "Hazardous",
		"howTitle":    "How the chamber works",
		"howBody":     "Each source follows a daily rhythm (traffic rushes at 8h and 18h, industry runs flat by day, biomass peaks in the evening). Wind disperses, rain washes out, and a thermal inversion caps the mixing layer overnight. The AQI uses the US EPA PM2.5 breakpoints (2024 revision) on the 24-hour mean.",
		"honestTitle": "Honest limits",
		"honestBody":  "Educational simulation with relative emission units (0–100). It is not a forecast, does not replace official air-quality monitoring, and is not health advice. For alerts, follow your local environmental agency.",
		"local":       "Local & private · 127.0.0.1:10240 · no cloud, no telemetry",
		"atHour":      "at", "error": "Simulation failed", "language": "Language",
	},
	"pt": {
		"title": "ARA 1024 — Laboratório de Qualidade do Ar", "tagline": "Uma câmara escura para testar o ar: emissões, vento e chuva entram, uma curva de PM2.5 de 24 horas sai.",
		"aqi24": "IQA · média de 24 h", "peak": "Pico de PM2.5", "mean": "Média de PM2.5", "hoursAbove": "Horas acima de 35,4 µg/m³",
		"traffic": "Emissões do tráfego", "industry": "Emissões da indústria", "biomass": "Queima de biomassa",
		"wind": "Vento (km/h)", "rain": "Chuva (mm/dia)", "inversion": "Inversão térmica",
		"on": "ligada", "off": "desligada", "simulate": "Simular", "setBaseline": "Fixar como base", "clearBaseline": "Limpar base",
		"baseline": "Cenário base", "current": "Cenário atual", "deltaMean": "Variação da média de PM2.5", "deltaAqi": "Variação do IQA",
		"presets": "Cenários prontos", "presetRush": "Cidade na hora do pico", "presetRain": "Frente chuvosa", "presetInversion": "Noite de inversão", "presetClean": "Dia de ar limpo",
		"curveTitle": "PM2.5 ao longo de 24 horas (µg/m³)", "threshold": "35,4 — início de “insalubre para grupos sensíveis”",
		"cat_good": "Boa", "cat_moderate": "Moderada", "cat_usg": "Insalubre para grupos sensíveis",
		"cat_unhealthy": "Insalubre", "cat_very_unhealthy": "Muito insalubre", "cat_hazardous": "Perigosa",
		"howTitle":    "Como a câmara funciona",
		"howBody":     "Cada fonte segue um ritmo diário (o tráfego tem pico às 8h e às 18h, a indústria roda constante de dia, a biomassa sobe à noite). O vento dispersa, a chuva lava as partículas e a inversão térmica tampa a camada de mistura durante a noite. O IQA usa os breakpoints de PM2.5 da EPA dos EUA (revisão de 2024) sobre a média de 24 horas.",
		"honestTitle": "Limites honestos",
		"honestBody":  "Simulação educacional com unidades relativas de emissão (0–100). Não é previsão, não substitui o monitoramento oficial de qualidade do ar e não é orientação de saúde. Para alertas, siga o órgão ambiental da sua região.",
		"local":       "Local e privado · 127.0.0.1:10240 · sem nuvem, sem telemetria",
		"atHour":      "às", "error": "A simulação falhou", "language": "Idioma",
	},
	"es": {
		"title": "ARA 1024 — Laboratorio de Calidad del Aire", "tagline": "Una cámara oscura para probar el aire: entran emisiones, viento y lluvia, sale una curva de PM2.5 de 24 horas.",
		"aqi24": "ICA · media de 24 h", "peak": "Pico de PM2.5", "mean": "Media de PM2.5", "hoursAbove": "Horas por encima de 35,4 µg/m³",
		"traffic": "Emisiones del tráfico", "industry": "Emisiones de la industria", "biomass": "Quema de biomasa",
		"wind": "Viento (km/h)", "rain": "Lluvia (mm/día)", "inversion": "Inversión térmica",
		"on": "activada", "off": "desactivada", "simulate": "Simular", "setBaseline": "Fijar como base", "clearBaseline": "Borrar base",
		"baseline": "Escenario base", "current": "Escenario actual", "deltaMean": "Variación de la media de PM2.5", "deltaAqi": "Variación del ICA",
		"presets": "Escenarios listos", "presetRush": "Ciudad en hora pico", "presetRain": "Frente lluvioso", "presetInversion": "Noche de inversión", "presetClean": "Día de aire limpio",
		"curveTitle": "PM2.5 durante 24 horas (µg/m³)", "threshold": "35,4 — inicio de «insalubre para grupos sensibles»",
		"cat_good": "Buena", "cat_moderate": "Moderada", "cat_usg": "Insalubre para grupos sensibles",
		"cat_unhealthy": "Insalubre", "cat_very_unhealthy": "Muy insalubre", "cat_hazardous": "Peligrosa",
		"howTitle":    "Cómo funciona la cámara",
		"howBody":     "Cada fuente sigue un ritmo diario (el tráfico tiene picos a las 8h y a las 18h, la industria trabaja constante de día, la biomasa sube por la noche). El viento dispersa, la lluvia lava las partículas y la inversión térmica tapa la capa de mezcla durante la noche. El ICA usa los puntos de corte de PM2.5 de la EPA de EE. UU. (revisión de 2024) sobre la media de 24 horas.",
		"honestTitle": "Límites honestos",
		"honestBody":  "Simulación educativa con unidades relativas de emisión (0–100). No es un pronóstico, no sustituye el monitoreo oficial de la calidad del aire y no es consejo de salud. Para alertas, sigue a la agencia ambiental de tu región.",
		"local":       "Local y privado · 127.0.0.1:10240 · sin nube, sin telemetría",
		"atHour":      "a las", "error": "La simulación falló", "language": "Idioma",
	},
}

// CLI strings per language for demo/simulate output.
var cliDicts = map[string]map[string]string{
	"en": {"mean": "Mean PM2.5", "peak": "Peak PM2.5", "aqi": "AQI (24 h)", "hoursAbove": "Hours above 35.4 µg/m³", "delta": "Intervention vs base", "cat_good": "Good", "cat_moderate": "Moderate", "cat_usg": "Unhealthy for sensitive groups", "cat_unhealthy": "Unhealthy", "cat_very_unhealthy": "Very unhealthy", "cat_hazardous": "Hazardous"},
	"pt": {"mean": "Média de PM2.5", "peak": "Pico de PM2.5", "aqi": "IQA (24 h)", "hoursAbove": "Horas acima de 35,4 µg/m³", "delta": "Intervenção vs. base", "cat_good": "Boa", "cat_moderate": "Moderada", "cat_usg": "Insalubre para grupos sensíveis", "cat_unhealthy": "Insalubre", "cat_very_unhealthy": "Muito insalubre", "cat_hazardous": "Perigosa"},
	"es": {"mean": "Media de PM2.5", "peak": "Pico de PM2.5", "aqi": "ICA (24 h)", "hoursAbove": "Horas por encima de 35,4 µg/m³", "delta": "Intervención vs. base", "cat_good": "Buena", "cat_moderate": "Moderada", "cat_usg": "Insalubre para grupos sensibles", "cat_unhealthy": "Insalubre", "cat_very_unhealthy": "Muy insalubre", "cat_hazardous": "Peligrosa"},
}
