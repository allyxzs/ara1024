<p align="center"><a href="README.md">English</a> · <strong>Português</strong> · <a href="README.es.md">Español</a></p>

<p align="center">
  <img src="assets/demo.gif" width="820" alt="Câmara de ar do ARA 1024: cortar emissões de tráfego e biomassa derruba a curva de PM2.5 e o IQA cai de 152 para 117">
</p>

<p align="center">
  <img src="assets/logo.svg" width="96" alt="Curva de PM2.5 azul-elétrica cruzando o limiar âmbar de 35,4 dentro do anel escuro da câmara">
</p>

<h1 align="center">ARA 1024 — Laboratório de Qualidade do Ar</h1>

<p align="center"><em>Uma câmara escura para testar o ar: emissões, vento e chuva entram, uma curva de PM2.5 de 24 horas sai.</em></p>

<p align="center">
  <img src="assets/print.png" width="820" alt="Dashboard escuro da câmara de ar: IQA 152 em número grande, curva de PM2.5 com pico de 111 µg/m³ às 8h, controles de emissões e clima">
</p>

O **Laboratório de Qualidade do Ar** simula **cenários de qualidade do
ar** na sua própria máquina. Ajuste as emissões de tráfego, indústria
e queima de biomassa (0–100), o vento, a chuva e o interruptor de
inversão térmica; ele responde com uma **curva determinística de
PM2.5 de 24 horas**, o **IQA** (breakpoints de PM2.5 da EPA dos EUA,
revisão de 2024, sobre a média de 24 horas), pico e média de
concentração, horas acima de 35,4 µg/m³ e uma **comparação entre
cenário base e intervenção** para ver o que um corte no tráfego ou na
biomassa faria com o mesmo dia.

É o agente **1024** da família ARA **10xx Mundo Físico & Ambiente**:
Go só com a biblioteca padrão, sem nuvem, sem conta, sem telemetria.
A interface é totalmente **trilíngue — inglês, português e espanhol**
(inglês por padrão, seletor no topo, preferência salva no navegador).

## A demonstração

`./bin/ara1024 demo` roda um dia fictício fixo (2026-12-17): um dia
útil de inverno sob inversão térmica, e depois o mesmo dia com
tráfego −40% e biomassa −60%. Os mesmos números em qualquer máquina:

| Cenário | Média de PM2.5 | Pico | IQA (24 h) | Horas > 35,4 |
|---|---|---|---|---|
| Dia útil de inverno, inversão | **57,0 µg/m³** | 111,0 µg/m³ às 08h | **152 — Insalubre** | 20/24 |
| Tráfego −40%, biomassa −60% | **42,0 µg/m³** | 77,4 µg/m³ às 08h | **117 — Insalubre para grupos sensíveis** | 16/24 |
| Intervenção vs. base | **−26,3%** | −30,3% | **−35** | — |

<p align="center">
  <img src="assets/grafico.svg" width="820" alt="Gráfico gerado pelo próprio ARA 1024: curva base âmbar contra curva de intervenção azul-elétrica ao longo de 24 horas, limiar de 35,4 tracejado">
</p>

## Como o modelo funciona

Cada fonte segue um ritmo diário — o tráfego tem pico nos horários de
pico das 8h e das 18h, a indústria roda constante durante o dia útil
e a queima de biomassa sobe à noite. O vento dispersa, a chuva lava
as partículas e a inversão térmica tampa a camada de mistura,
prendendo a poluição com mais força durante a noite e no começo da
manhã:

```
PM2.5(h) = fundo + k · emissão(h) / dispersão · lavagem · inversão(h)
```

O IQA converte a média de PM2.5 de 24 horas pela tabela de
breakpoints da EPA (Boa ≤ 9,0; Moderada ≤ 35,4; Insalubre para grupos
sensíveis ≤ 55,4; Insalubre ≤ 125,4; Muito insalubre ≤ 225,4;
Perigosa acima).

## Como rodar

```sh
./bin/ara1024 demo                      # demonstração determinística
./bin/ara1024 demo --lang pt            # demonstração em português (en|pt|es)
./bin/ara1024 simulate exemplo/cenario.json
./bin/ara1024 grafico assets/grafico.svg
./bin/ara1024 serve                     # http://127.0.0.1:10240
./bin/ara1024 --version
make check                              # testes + diff do gráfico + demo + exemplo
```

Um cenário é JSON simples — um cenário único, ou um par `base` /
`intervention` para comparação:

```json
{"traffic": 70, "industry": 45, "biomass": 55,
 "wind_kmh": 6, "rain_mm": 0, "inversion": true}
```

## API (só local, 127.0.0.1:10240)

| Rota | O quê |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1024","porta":10240}` |
| `GET /api/demo` | a comparação fixa da demonstração em JSON |
| `POST /api/simulate` | um cenário, ou `{"base":…,"intervention":…}` |

## Testes

`go test ./...` cobre os breakpoints da EPA, o determinismo, os
efeitos de vento/chuva/inversão, a validação, a comparação da
demonstração, a API, a página trilíngue (mesmo conjunto de chaves em
EN/PT/ES) e os três READMEs. O CI roda testes, demonstração, o
cenário de exemplo e um diff byte a byte do gráfico no ubuntu-24.04.

## Privacidade

Tudo roda localmente: o servidor escuta só em `127.0.0.1:10240`, não
há requisições externas, CDN, telemetria nem dependências além da
biblioteca padrão do Go. Seus cenários nunca saem da sua máquina.

## Limites honestos

Isto é uma **simulação educacional** com unidades relativas de
emissão (0–100) e um modelo simplificado de dispersão. **Não é
previsão**, **não substitui o monitoramento oficial de qualidade do
ar** e **não é orientação de saúde**. Para alertas e orientações
reais, siga o órgão ambiental da sua região.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
