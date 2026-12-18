# ARA 1512 — Cofre de Garantias

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1512 logo">

> Guarde todas as garantias de produtos em uma gaveta e receba alertas antes de a cobertura acabar.

## O que faz

**Cofre de Garantias** (Go, local-first) — product warranty vault with expiry alerts. UI metaphor: *warranty card drawer*, accent `#38bdf8`, dark premium glass dashboard. The web interface is complete in English (default), Portuguese and Spanish, with a visible EN/PT/ES selector and the preference saved in `localStorage`.

## Print da interface

![print](assets/print.png)

## Demonstração determinística

```bash
./bin/ara1512 demo
./bin/ara1512 vault exemplo/garantias.json
```

```text
{
  "agente": "ara1512",
  "reference_date": "2026-12-18",
  "active": 2,
  "expiring": 1,
  "expired": 1,
  "metrics": [
    {
      "label": "active",
      "value": "2"
    },
    {
      "label": "expiring ≤60d",
      "value": "1"
    },
    {
      "label": "expired",
      "value": "1"
    }
  ],
  "rows": [
    "Phone P12 (ExampleMobile) · serial PH-310 · bought 2024-01-15 · warranty until 2025-01-15 · -702 days · expired",
    "Washer W9 (ExampleHome) · serial WS-778 · bought 2024-12-28 · warranty until 2026-12-28 · 10 days · expiring soon",
    "Notebook Pro 14 (ExampleTech) · serial NB-001 · bought 2025-06-10 · warranty until 2027-06-10 · 174 days · active",
    "Fridge F4 (ExampleHome) · serial FR-552 · bought 2026-03-01 · warranty until 2029-03-01 · 804 days · active"
  ],
  "notes": [
    "Keep invoice and serial number with each card; photograph the receipt before it fades.",
    "General information only — not legal advice; warranty terms vary by country, seller and contract."
  ],
  "chart": [
    {
      "label": "active",
      "value": 2
    },
    {
      "label": "expiring",
      "value": 1
    },
    {
      "label": "expired",
      "value": 1
    }
  ],
  "input": {
    "reference_date": "2026-12-18",
    "items": [
      {
        "product": "Notebook Pro 14",
        "brand": "ExampleTech",
        "purchase": "2025-06-10",
        "warranty_months":
…
```

## Gráfico

![chart](assets/grafico.svg)

## Como rodar

```bash
./bin/ara1512 serve          # http://127.0.0.1:15120
./bin/ara1512 --version
make check
```

## API local

- `GET /api/health` → `{"ok":true,"agente":"ara1512","porta":15120}`
- `GET /api/demo` → deterministic demo result (reference date 2026-12-18, fictional data)
- `POST /api/vault` → JSON body like `exemplo/garantias.json`

## Testes

```bash
make check   # tests + demo + chart diff + example command, in a clean copy too
```

Tests cover the domain core, the three interface languages (same i18n keys in EN/PT/ES, selector, saved preference) and the three linked READMEs.

## Privacidade

Roda só em `127.0.0.1`, só biblioteca padrão, zero dependências, sem conta, sem telemetria e sem chamadas externas. Seu JSON fica na sua máquina.

## Limites honestos

Limite honesto: apenas informação geral e organização — não é aconselhamento jurídico e não substitui advogado, órgão de defesa do consumidor, ouvidoria do banco ou autoridade oficial. Regras e prazos variam por país e contrato; verifique antes de agir.

## Licença

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
