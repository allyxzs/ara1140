<p align="center"><img src="assets/demo.gif" alt="Demo do ARA 1140" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo do ARA 1140" width="120"></p>

# ARA 1140 — Companheiro de Audição

**Sua rotina de audição, dose estimada e checklist de cuidados — só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1140/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1140 (Companheiro de Audição, família ARA 11xx) acompanha rotinas e cuidados de audição. Você registra atividades com o nível sonoro **que você estima** (`estimatedDb`) e a duração; ele estima a dose sonora pelo critério 85 dB / 8 h com troca de 3 dB (tipo NIOSH: minutos permitidos = 480 / 2^((dB−85)/3), ou seja, 85 dB por 480 min = 100% e 88 dB por 240 min = 100%).

- Dose estimada por atividade, por dia, dose diária média e maiores contribuições
- Checklist de cuidados: limpeza, bateria, proteção, pausas silenciosas, guardar seco
- Alertas para dias em/acima de 100% ou 200%, registros muito altos, proteção ou pausas faltando
- Dashboard de ondas sonoras violeta/ciano com medidor de exposição estimada e estimador rápido por controles
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo offline determinística, gráfico SVG gerado pelo próprio código

> **Estimativa, não medição.** Esta página e este programa **não** medem som: seu navegador/computador não está medindo decibéis aqui. Todo número vem dos níveis que você informa.

## Interface

![ARA 1140](assets/print.png)

## Gráfico gerado pelo próprio código

![gráfico](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Go, só biblioteca padrão.

```bash
./bin/ara1140 demo
./bin/ara1140 demo --lang pt
./bin/ara1140 analyze exemplo/rotina.json
./bin/ara1140 grafico assets/grafico.svg
./bin/ara1140 serve   # http://127.0.0.1:11400
make check
```

## Demo determinística

```text
ARA 1140 — Hearing Companion (demo, 2026-12-17)
Estimated dose from user-reported levels (85 dB/8h, 3 dB exchange) — not a measurement.
- 2026-12-17 Live music rehearsal     120 min   94.0 dB est.  allowed    60.0 min  dose 200.00%  share  65.7%
- 2026-12-16 Workshop                 180 min   88.0 dB est.  allowed   240.0 min  dose  75.00%  share  24.6%
max daily 200.00% on 2026-12-17 · avg daily 76.08% · total 304.33% over 4 days · top: Live music rehearsal
care checklist 4/5 (80%) missing [protectionUsed] · alerts [dose_over_200 protection_missing care_incomplete]
```

## Exemplo de entrada

Veja [`exemplo/rotina.json`](exemplo/rotina.json) — dados fictícios fixos (data de referência 2026-12-17), totalmente offline:

```json
{"entries":[{"date":"2026-12-17","activity":"Live music rehearsal","minutes":120,"estimatedDb":94}],
 "hearingAidCare":{"cleaned":true,"batteryChecked":true,"protectionUsed":false,"quietBreaks":true,"dryStorage":true}}
```

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1140","porta":11400}` |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/analyze` | analisa `{"entries":[...],"hearingAidCare":{...}}` |

## Testes

```bash
make test
make check   # testes + diff byte a byte do gráfico + demo + exemplo
```

Os testes cobrem a fórmula da dose (85 dB/480 min = 100%, 88 dB/240 min = 100%), servidor/health/demo, a página trilíngue (mesmo conjunto de chaves i18n em EN/PT/ES) e os três READMEs se linkando.

## Privacidade

Roda só em `127.0.0.1:11400`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

É uma **estimativa educacional** a partir dos níveis que você informa. **Não é medição de som**, não é diagnóstico e não substitui audiologista ou otorrino. A exposição real depende do nível verdadeiro no seu ouvido, do ajuste da proteção auditiva e da suscetibilidade individual. **Perda auditiva súbita, zumbido unilateral súbito ou tontura intensa precisam de atendimento médico urgente** — não espere uma consulta de rotina.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
