# 47 — Review Sentiment

A bilingual (ES/EN) Go web application powered by **Google ADK for Go** (`google.golang.org/adk/v2`) and **Gemini** that lets small-business owners paste one customer review at a time and inspect a typed, evidence-backed sentiment and aspect reading.

## Purpose and Scope

- **Single-review analysis:** Paste one review (with an optional review ID) and inspect its overall sentiment, numeric score, confidence band, aspects, and exact source-language quotes.
- **Evidence-first:** Every aspect and evidence span is validated verbatim against the submitted review text so unsupported claims are rejected.
- **Honest uncertainty:** Uses a closed five-label sentiment vocabulary (`positive`, `negative`, `neutral`, `mixed`, `ambiguous`) so mixed or sarcastic reviews stay mixed/ambiguous rather than forced.
- **Privacy & safety boundaries:**
  - Strips personal details (email addresses and phone numbers) before sending text to Gemini or presenting results.
  - Uses ephemeral in-memory ADK sessions per request; submissions are never persisted to disk or retained across requests.
  - Never logs API keys or raw review text.
  - Always marks results as `requires_human_review: true`; no customer or employee action follows automatically.
- **Intentional non-goals (MVP):** No review-platform ingestion, no trend aggregation, no automated customer replies, no review history, and no online deployment.

## Requirements

- Go 1.26.6+ (or Go 1.25+ with toolchain auto-download)
- A Gemini API key (`GOOGLE_API_KEY` or `GEMINI_API_KEY`)

## Run Locally

```bash
export GOOGLE_API_KEY="your-api-key"
# Optional overrides:
# export ADK_MODEL="gemini-2.5-flash"
# export PORT="8080"

go run .
```

Open `http://localhost:8080` in your browser (use the `ES | EN` toggle in the header to switch languages).

> **UI preview without an API key:** If you run `go run .` without `GOOGLE_API_KEY` or `GEMINI_API_KEY`, the server still starts so you can inspect the bilingual interface and synthetic example; submitting a review returns a localized configuration notice (`HTTP 503`).

## Project Structure

```text
47-review-sentiment/
├── main.go                          # HTTP server entrypoint, env config, graceful shutdown
├── internal/
│   ├── reviews/                     # Typed single-review contract, PII redaction, evidence validation, fixtures
│   ├── analyzer/                    # Google ADK v2 LLM agent + Gemini client + strict genai.Schema
│   ├── presentation/                # Bilingual "Vidriera de barrio" HTML/CSS renderer (embed templates)
│   └── web/                         # net/http handlers, security headers, localized error mapping
├── PRODUCT.md                       # Confirmed product brief and principles
├── DESIGN.md                        # Visual direction ("Vidriera de barrio") and design tokens
└── odd/tasks/review-sentiment-web.md
```

## Contract Highlights

- **Missing Review ID:** When submitted blank, normalized to `NO-ID` with `id_provided: false`. When supplied, preserved verbatim and verified against the model output.
- **Missing Locale:** Normalized to `auto`; the model reports the detected language while evidence quotes remain in the review's original language.
- **Endpoints:**
  - `GET /` (`?lang=es` or `?lang=en`) — Bilingual workspace
  - `POST /analyze` — Validates input, runs ephemeral ADK analysis, renders evidence-backed result
  - `GET /healthz` — Returns `{"status":"ok"}`

## Testing

All unit and HTTP tests run completely offline (ADK pipeline tests use an in-process fake `model.LLM`):

```bash
go test -v ./...
```
