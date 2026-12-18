<p align="center"><img src="assets/demo.gif" alt="ARA 1592 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1592 logo" width="120"></p>

# ARA 1592 — Arbitration Explainer

**Leia uma cláusula de arbitragem item a item: o que ela define, o que deixa em aberto e onde estão os riscos de custo e de recurso.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1592/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1592 é um agente local e privado (arbitration table scale). Você fornece uma lista JSON de itens — cada um com valor (USD), peso/prioridade, estado (defined in clause / not defined), sinal de atenção (risk / attention), deslocamento em dias e grupo — e ele calcula pontuação ponderada, totais, sinalizados, atrasados e observações concretas, como lacunas de alta prioridade. Tudo roda na sua máquina; a demo usa dados fictícios fixos (data de referência 2026-12-18).

- Trilingual interface EN (default) / PT / ES with selector and saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself
- Go, standard library only, zero dependencies

## Interface

![ARA 1592](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

```bash
./bin/ara1592 demo
./bin/ara1592 explain exemplo/clausula.json
./bin/ara1592 grafico assets/grafico.svg
./bin/ara1592 serve   # http://127.0.0.1:15920
make check
```

## Demo determinística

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

## Entrada de exemplo

`exemplo/clausula.json` — fictional, fixed data, fully offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1592","porta":15920}` |
| GET | `/api/demo` | deterministic demo summary |
| POST | `/api/explain` | analyze a JSON body in the example format |

## Testes

Os testes cobrem a pontuação central, o gráfico determinístico, a demo e a interface trilíngue (dicionários EN/PT/ES com as mesmas chaves, seletor de idioma e os três READMEs linkados).

```bash
make check
```

## Privacidade

Escuta somente em 127.0.0.1, sem rede externa, sem CDN, sem telemetria, só biblioteca padrão, zero dependências. Seus dados nunca saem da máquina.

## Limites honestos

Limites honestos: esta ferramenta só organiza as informações que você fornece. Não é aconselhamento jurídico e não substitui advogado, defensor público, tribunal, mediador, árbitro, órgão de defesa do consumidor, regulador funerário ou de cemitérios, nem qualquer outro profissional qualificado ou órgão oficial. Regras, taxas, direitos e prazos variam por lugar e mudam com o tempo — confirme tudo com a autoridade competente ou um profissional qualificado antes de agir.

## Licença

MIT © 2026 allyxzs
