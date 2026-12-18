# ARA 1512 — Warranty Vault

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1512 logo">

> Keep every product warranty in one drawer and get expiry alerts before coverage runs out.

## What it does

**Warranty Vault** (Go, local-first) — product warranty vault with expiry alerts. UI metaphor: *warranty card drawer*, accent `#38bdf8`, dark premium glass dashboard. The web interface is complete in English (default), Portuguese and Spanish, with a visible EN/PT/ES selector and the preference saved in `localStorage`.

## Screenshot

![print](assets/print.png)

## Deterministic demo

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

## Chart

![chart](assets/grafico.svg)

## Run it

```bash
./bin/ara1512 serve          # http://127.0.0.1:15120
./bin/ara1512 --version
make check
```

## Local API

- `GET /api/health` → `{"ok":true,"agente":"ara1512","porta":15120}`
- `GET /api/demo` → deterministic demo result (reference date 2026-12-18, fictional data)
- `POST /api/vault` → JSON body like `exemplo/garantias.json`

## Tests

```bash
make check   # tests + demo + chart diff + example command, in a clean copy too
```

Tests cover the domain core, the three interface languages (same i18n keys in EN/PT/ES, selector, saved preference) and the three linked READMEs.

## Privacy

Runs only on `127.0.0.1`, standard library only, zero dependencies, no account, no telemetry and no external network calls. Your JSON stays on your machine.

## Honest limits

Honest limit: general information and organization only — not legal advice and no substitute for a lawyer, consumer-protection body, bank ombudsman or official authority. Rules and deadlines vary by country and contract; verify before acting.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
