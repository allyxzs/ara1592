<p align="center"><img src="assets/demo.gif" alt="ARA 1592 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1592 logo" width="120"></p>

# ARA 1592 — Arbitration Explainer

**Lea una cláusula de arbitraje punto por punto: qué define, qué deja abierto y dónde están los riesgos de costo y de apelación.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1592/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1592 es un agente local y privado (arbitration table scale). Usted proporciona una lista JSON de elementos — cada uno con importe (USD), peso/prioridad, estado (defined in clause / not defined), marca de atención (risk / attention), desplazamiento en días y grupo — y calcula una puntuación ponderada, totales, marcados, vencidos y observaciones concretas, como lagunas de alta prioridad. Todo se ejecuta en su máquina; la demo usa datos ficticios fijos (fecha de referencia 2026-12-18).

- Trilingual interface EN (default) / PT / ES with selector and saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself
- Go, standard library only, zero dependencies

## Interfaz

![ARA 1592](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

```bash
./bin/ara1592 demo
./bin/ara1592 explain exemplo/clausula.json
./bin/ara1592 grafico assets/grafico.svg
./bin/ara1592 serve   # http://127.0.0.1:15920
make check
```

## Demo determinista

```text
ARA 1592 — Arbitration Explainer (demo, 2026-12-18)
score 52/100 · items 8 · total 9000.00 USD · done 4/8 · flagged 4 · overdue 0
- Seat and venue 1200.00 USD defined in clause
- Arbitration rules named 0.00 USD defined in clause
- Number of arbitrators 3000.00 USD not defined · risk / attention
- Language of proceedings 800.00 USD not defined
- Appeal limits explained 0.00 USD defined in clause · risk / attention
- Cost sharing between parties 2500.00 USD not defined · risk / attention
- Confidentiality 0.00 USD defined in clause
- Emergency relief carve-out 1500.00 USD not defined · risk / attention
insight: High-priority gap: Number of arbitrators (not defined).
insight: High-priority gap: Cost sharing between parties (not defined).
insight: Risk / attention items: 4 of 8, 78% of the total USD.
insight: Partly ready; close the high-priority gaps first.
```

## Entrada de ejemplo

`exemplo/clausula.json` — fictional, fixed data, fully offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1592","porta":15920}` |
| GET | `/api/demo` | deterministic demo summary |
| POST | `/api/explain` | analyze a JSON body in the example format |

## Pruebas

Las pruebas cubren la puntuación central, el gráfico determinista, la demo y la interfaz trilingüe (diccionarios EN/PT/ES con las mismas claves, selector de idioma y los tres README enlazados).

```bash
make check
```

## Privacidad

Escucha solo en 127.0.0.1, sin red externa, sin CDN, sin telemetría, solo biblioteca estándar, cero dependencias. Sus datos nunca salen de la máquina.

## Límites honestos

Límites honestos: esta herramienta solo organiza la información que usted proporciona. No es asesoramiento legal y no sustituye a un abogado, defensor público, tribunal, mediador, árbitro, organismo de protección al consumidor, regulador funerario o de cementerios, ni a ningún otro profesional cualificado u organismo oficial. Las reglas, tarifas, derechos y plazos varían según el lugar y cambian con el tiempo: confirme todo con la autoridad competente o un profesional cualificado antes de actuar.

## Licencia

MIT © 2026 allyxzs
