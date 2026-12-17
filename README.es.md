<p align="center"><a href="README.md">English</a> · <a href="README.pt-BR.md">Português</a> · <strong>Español</strong></p>

<p align="center">
  <img src="assets/demo.gif" width="820" alt="Cámara de aire del ARA 1024: recortar las emisiones de tráfico y biomasa baja la curva de PM2.5 y el ICA cae de 152 a 117">
</p>

<p align="center">
  <img src="assets/logo.svg" width="96" alt="Curva de PM2.5 azul eléctrico cruzando el umbral ámbar de 35,4 dentro del anillo oscuro de la cámara">
</p>

<h1 align="center">ARA 1024 — Laboratorio de Calidad del Aire</h1>

<p align="center"><em>Una cámara oscura para probar el aire: entran emisiones, viento y lluvia, sale una curva de PM2.5 de 24 horas.</em></p>

<p align="center">
  <img src="assets/print.png" width="820" alt="Panel oscuro de la cámara de aire: ICA 152 en número grande, curva de PM2.5 con pico de 111 µg/m³ a las 8h, controles de emisiones y clima">
</p>

El **Laboratorio de Calidad del Aire** simula **escenarios de calidad
del aire** en tu propia máquina. Ajusta las emisiones de tráfico,
industria y quema de biomasa (0–100), el viento, la lluvia y el
interruptor de inversión térmica; responde con una **curva
determinista de PM2.5 de 24 horas**, el **ICA** (puntos de corte de
PM2.5 de la EPA de EE. UU., revisión de 2024, sobre la media de 24
horas), pico y media de concentración, horas por encima de 35,4
µg/m³ y una **comparación entre escenario base e intervención** para
ver qué haría un recorte del tráfico o de la biomasa con el mismo día.

Es el agente **1024** de la familia ARA **10xx Mundo Físico &
Ambiente**: Go solo con la biblioteca estándar, sin nube, sin cuenta,
sin telemetría. La interfaz es totalmente **trilingüe — inglés,
portugués y español** (inglés por defecto, selector en la cabecera,
preferencia guardada en el navegador).

## La demostración

`./bin/ara1024 demo` ejecuta un día ficticio fijo (2026-12-17): un
día laborable de invierno bajo inversión térmica, y después el mismo
día con tráfico −40% y biomasa −60%. Los mismos números en cualquier
máquina:

| Escenario | Media de PM2.5 | Pico | ICA (24 h) | Horas > 35,4 |
|---|---|---|---|---|
| Día laborable de invierno, inversión | **57,0 µg/m³** | 111,0 µg/m³ a las 08h | **152 — Insalubre** | 20/24 |
| Tráfico −40%, biomasa −60% | **42,0 µg/m³** | 77,4 µg/m³ a las 08h | **117 — Insalubre para grupos sensibles** | 16/24 |
| Intervención vs. base | **−26,3%** | −30,3% | **−35** | — |

<p align="center">
  <img src="assets/grafico.svg" width="820" alt="Gráfico generado por el propio ARA 1024: curva base ámbar contra curva de intervención azul eléctrico durante 24 horas, umbral de 35,4 discontinuo">
</p>

## Cómo funciona el modelo

Cada fuente sigue un ritmo diario: el tráfico tiene picos en las
horas pico de las 8h y las 18h, la industria trabaja constante
durante el día laborable y la quema de biomasa sube por la noche. El
viento dispersa, la lluvia lava las partículas y la inversión térmica
tapa la capa de mezcla, atrapando la contaminación con más fuerza
durante la noche y a primera hora de la mañana:

```
PM2.5(h) = fondo + k · emisión(h) / dispersión · lavado · inversión(h)
```

El ICA convierte la media de PM2.5 de 24 horas con la tabla de
puntos de corte de la EPA (Buena ≤ 9,0; Moderada ≤ 35,4; Insalubre
para grupos sensibles ≤ 55,4; Insalubre ≤ 125,4; Muy insalubre
≤ 225,4; Peligrosa por encima).

## Cómo ejecutarlo

```sh
./bin/ara1024 demo                      # demostración determinista
./bin/ara1024 demo --lang es            # demostración en español (en|pt|es)
./bin/ara1024 simulate exemplo/cenario.json
./bin/ara1024 grafico assets/grafico.svg
./bin/ara1024 serve                     # http://127.0.0.1:10240
./bin/ara1024 --version
make check                              # pruebas + diff del gráfico + demo + ejemplo
```

Un escenario es JSON simple: un escenario único, o un par `base` /
`intervention` para comparar:

```json
{"traffic": 70, "industry": 45, "biomass": 55,
 "wind_kmh": 6, "rain_mm": 0, "inversion": true}
```

## API (solo local, 127.0.0.1:10240)

| Ruta | Qué |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1024","porta":10240}` |
| `GET /api/demo` | la comparación fija de la demostración en JSON |
| `POST /api/simulate` | un escenario, o `{"base":…,"intervention":…}` |

## Pruebas

`go test ./...` cubre los puntos de corte de la EPA, el
determinismo, los efectos de viento/lluvia/inversión, la validación,
la comparación de la demostración, la API, la página trilingüe (mismo
conjunto de claves en EN/PT/ES) y los tres READMEs. El CI ejecuta
pruebas, demostración, el escenario de ejemplo y un diff byte a byte
del gráfico en ubuntu-24.04.

## Privacidad

Todo se ejecuta localmente: el servidor escucha solo en
`127.0.0.1:10240`, no hay peticiones externas, CDN, telemetría ni
dependencias más allá de la biblioteca estándar de Go. Tus escenarios
nunca salen de tu máquina.

## Límites honestos

Esto es una **simulación educativa** con unidades relativas de
emisión (0–100) y un modelo simplificado de dispersión. **No es un
pronóstico**, **no sustituye el monitoreo oficial de la calidad del
aire** y **no es consejo de salud**. Para alertas y orientación
reales, sigue a la agencia ambiental de tu región.

## Licencia

MIT — Copyright (c) 2026 allyxzs. Ver [LICENSE](LICENSE).
