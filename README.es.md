<p align="center"><img src="assets/demo.gif" alt="Demo de ARA 1140" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo de ARA 1140" width="120"></p>

# ARA 1140 — Compañero de Audición

**Tu rutina de audición, dosis estimada y lista de cuidados — solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1140/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1140 (Companheiro de Audição, familia ARA 11xx) acompaña rutinas y cuidados de la audición. Registras actividades con el nivel sonoro **que tú estimas** (`estimatedDb`) y su duración; estima la dosis sonora con el criterio 85 dB / 8 h e intercambio de 3 dB (tipo NIOSH: minutos permitidos = 480 / 2^((dB−85)/3), es decir, 85 dB durante 480 min = 100% y 88 dB durante 240 min = 100%).

- Dosis estimada por actividad, por día, dosis diaria media y mayores contribuciones
- Lista de cuidados: limpieza, batería, protección, pausas silenciosas, guardado seco
- Alertas para días en/por encima del 100% o 200%, registros muy altos, protección o pausas faltantes
- Panel de ondas sonoras violeta/cian con medidor de exposición estimada y estimador rápido con controles
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo sin conexión determinística, gráfico SVG generado por el propio código

> **Estimación, no medición.** Esta página y este programa **no** miden sonido: tu navegador/computadora no está midiendo decibeles aquí. Todo número viene de los niveles que informas.

## Interfaz

![ARA 1140](assets/print.png)

## Gráfico generado por el propio código

![gráfico](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Go, solo biblioteca estándar.

```bash
./bin/ara1140 demo
./bin/ara1140 demo --lang es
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

## Ejemplo de entrada

Ver [`exemplo/rotina.json`](exemplo/rotina.json) — datos ficticios fijos (fecha de referencia 2026-12-17), totalmente sin conexión:

```json
{"entries":[{"date":"2026-12-17","activity":"Live music rehearsal","minutes":120,"estimatedDb":94}],
 "hearingAidCare":{"cleaned":true,"batteryChecked":true,"protectionUsed":false,"quietBreaks":true,"dryStorage":true}}
```

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1140","porta":11400}` |
| GET | `/api/demo` | resumen de la demo determinística |
| POST | `/api/analyze` | analiza `{"entries":[...],"hearingAidCare":{...}}` |

## Pruebas

```bash
make test
make check   # pruebas + diff byte a byte del gráfico + demo + ejemplo
```

Las pruebas cubren la fórmula de la dosis (85 dB/480 min = 100%, 88 dB/240 min = 100%), servidor/health/demo, la página trilingüe (mismo conjunto de claves i18n en EN/PT/ES) y los tres README enlazándose entre sí.

## Privacidad

Funciona solo en `127.0.0.1:11400`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Es una **estimación educativa** a partir de los niveles que informas. **No es una medición de sonido**, no es un diagnóstico y no sustituye a un audiólogo ni a un otorrino. La exposición real depende del nivel verdadero en tu oído, del ajuste de la protección auditiva y de la susceptibilidad individual. **La pérdida auditiva súbita, el acúfeno unilateral súbito o el mareo intenso necesitan atención médica urgente** — no esperes una cita de rutina.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
