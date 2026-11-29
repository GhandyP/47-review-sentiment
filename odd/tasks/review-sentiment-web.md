# Review sentiment web application
Objective: Build a bilingual Go web app using Google ADK for business owners to paste customer reviews and inspect per-review sentiment/aspect analysis with evidence.
Branch: `feat/review-sentiment-web` from `main` at `7527db494b3456cd1a29ad2a410ca6e11c64aaaa`; delivery strategy `ask-on-risk`, feature-branch commits and push to `origin` authorized after verification; no PR, merge, or online deployment authorized.
Verification: `go test ./...` plus local HTTP/browser checks when runnable; baseline has no Go module or test suite. Forecast: about 700 authored changed lines.

## Specs
- S1: User's initial direction: “mira primero una exploracion y reconocimiento de este repo que la idea es hacer una nueva version desde cero de este pequeño proyecto d para mi github”
- S2: User's implementation direction: “mira la idea es que ahora vamos a hacer un odd para hacer este proyecto de web go google adk para montar en mi github”
- S3: Review input choice: “Pegarlas en un formulario”
- S4: Primary-user choice: “Dueña/o de negocio”
- S5: MVP-result choice: “Análisis por reseña”
- S6: Stack/delivery choice: “Go monolítico (recomendado)”
- S7: UI-language choice: “Bilingüe”
- S8: Inherited project purpose from README.md (preserve unless the user revises it): “Analyze supplied review text for sentiment, aspects, and evidence while preserving each review ID and avoiding unsupported customer conclusions.”
- S9: Inherited project boundary from README.md: “This is intentionally text-only: it does not read a review platform, aggregate trends, or respond to customers.”
- S10: Inherited safety boundary from README.md: “Treat results as aggregate signals, strip personal details, and require human review before any customer or employee action.”
- S11: Inherited README acceptance criteria: “Every review ID is preserved exactly once with evidence-backed labels.” “Mixed or ambiguous sentiment is represented rather than forced.” “Fixtures cover locale, sarcasm, duplicates, and aspect overlap.” “Individual customer actions never follow automatically from sentiment.” The duplicate-ID fixture is not applicable to the chosen one-review-per-submission flow unless batching or persistence is later authorized; retain locale, sarcasm, and aspect-overlap coverage.
- S12: Review granularity choice: “Una por envío”
- S13: Visual direction selected by the user: “Vidriera de barrio” (`optionId: assigned`), using `.impeccable/mocks/decision/assigned.html` as the code-led first-viewport composition.

## Tasks
- T1 — S1-S13 — inline — done — commit: pending; confirmed `PRODUCT.md`, captured the selected Operate direction, and wrote/read back `.impeccable/surfaces/main-go.md` with seed `363f53b0c46af827`. The user selected “Vidriera de barrio” (`assigned.html`); telemetry recorded.
- T2 — S2,S5,S8,S11,S12 — delegated (`gentle-ai-worker`, context backstop) — blocked — commit: pending; waiting for a working qualified writer after the narrowed offline task also stalled at startup; implement and test the typed single-review contract and evidence validation offline, without the provider. Allowed surfaces: `go.mod`, `internal/reviews/**`.
- T4 — S2,S5,S8,S10,S11 — delegated after T2 — pending — commit: pending; integrate Google ADK/Gemini with the verified contract. Risk: item 2 (review text sent to Gemini); do not log keys or raw text or persist submissions. Allowed surfaces: `go.mod`, `go.sum`, `internal/analyzer/**`.
- T3 — S2-S7,S9-S13 — after T2 and T4 — pending — commit: pending; build the Go HTTP single-review form/results flow in the selected “Vidriera de barrio” composition, with bilingual UI, states, tests, and user-facing run/configuration documentation. Allowed surfaces: `main.go`, `internal/web/**`, `README.md`.
- T5 — S1,S2,S6 — parent — pending after T2/T4/T3 — verify work units, commit and push the feature branch to `origin`; verify remote tip. No PR, merge, or deployment.

## Log
- L1 (2026-10-20), original user request: “mira primero una exploracion y reconocimiento de este repo que la idea es hacer una nueva version desde cero de este pequeño proyecto d para mi github”
- L2 (2026-10-20), repository request: “y creale un repo publico a en mi github a este proyecto tambien” — fulfilled at `https://github.com/GhandyP/47-review-sentiment`; initial public `main` commit is `7527db494b3456cd1a29ad2a410ca6e11c64aaaa`.
- L3 (2026-10-20), current implementation request: “mira la idea es que ahora vamos a hacer un odd para hacer este proyecto de web go google adk para montar en mi github”
- L4 (2026-10-20), structured user decisions: “Pegarlas en un formulario”; “Dueña/o de negocio”; “Análisis por reseña”; “Go monolítico (recomendado)”; “Bilingüe”.
- L5 (2026-10-20), repository evidence: baseline consisted of `README.md` and a thin `main.go` delegating to `github.com/GhandyP/adk-go-enterprise-cookbook/internal/adkhelper`; there was no `go.mod`, `go.sum`, local schema, or tests. `.atl/` is local tooling and ignored. User's per-review choice aligns with README's proposed ID-preserving analysis contract; treat batch metadata fields as inherited proposal until implementation resolves the contract.
- L6 (2026-10-20), primary-source research: Google ADK Go quickstart requires Go 1.25+ and imports `google.golang.org/adk/v2`; it demonstrates `gemini.NewModel` and says ADK Web is for development/debugging, not production. The app therefore needs its own Go web surface. `llmagent.Config.OutputSchema` accepts a `*genai.Schema` (Go Quickstart: https://github.com/google/adk-docs/blob/main/docs/get-started/go.md; API reference source: https://github.com/google/adk-go/blob/main/agent/llmagent/llmagent.go; ADK web caveat: https://github.com/google/adk-docs/blob/main/docs/get-started/go.md).
- L7 (2026-10-20), open design work: no user-facing UI exists yet and no visual identity is established. Impeccable context requires `PRODUCT.md`, then the new-work process for a code-led Operate surface. Product interview is complete; no visual direction is approved.
- L8 (2026-10-20), next: complete T1, mirror this document in Engram and synchronize `todo`, then implement T2 and T3 in order. No source code has been changed for this feature yet.
- L9 (2026-10-20), user clarified review granularity: “Una por envío”. The MVP form submits one review at a time; the README's duplicate-ID fixture does not apply to this flow unless batching or persistence is later authorized.
- L10 (2026-10-20), wrote `PRODUCT.md` from the confirmed interview. Impeccable has no incumbent UI or visual authority; `concept-seed --scope direction --mode operate` assigned candidate 4 with seed reference `seed:363f53b0c46af827`. No direction has been selected.
- L11 (2026-10-20), authored six first-viewport HTML decision sketches and started the local direction page at `http://127.0.0.1:40097/`. T1 awaits the user's selection; T2's analyzer work is independent of the visual choice.
- L12 (2026-10-20), T2 handles user-supplied review text sent to Gemini, so it is marked Risk item 2. The analyzer must not log API keys or raw review text or persist submissions; verify these boundaries with focused tests.
- L13 (2026-10-20), `gentle-ai-worker` task `mvh6ld0i-1-z3m7` timed out after 4 minutes while starting and returned no implementation or review output. The allowed Go surfaces remain absent/unmodified; no retry or alternate route was started. T2 is blocked because the required writer is unavailable.
- L14 (2026-10-20), direction wait job `job-2` reported that its server disappeared without an answer. Restarted the same payload; the new decision page was `http://127.0.0.1:45975/` and wait job `job-3` collected the answer.
- L15 (2026-10-20), the user selected “Vidriera de barrio” (`optionId: assigned`) and its sketch at `.impeccable/mocks/decision/assigned.html`. The assigned direction telemetry returned `choice recorded`.
- L16 (2026-10-20), wrote and read back `.impeccable/surfaces/main-go.md`; it carries the code-led Operate direction contract and exact seed reference `seed:363f53b0c46af827`. T1 is complete; application source code has not been changed.
- L17, user requested resumption: “continua el plan”. Confirmed the old worker is terminal (zero turns/tool calls), with no implementation to salvage. Split the original scope into an offline contract (T2) and the external provider adapter (T4) so domain behavior can be verified without dependency downloads or credentials.
- L18, the narrowed T2 worker `mx2e2f5q-1-r79o` also timed out after 4 minutes at `starting`. Git status shows no changes in `go.mod` or `internal/reviews`. No tests ran, and no further identical attempt was started. T4 and T3 remain pending on T2.
- L19, user authorized implementation and delivery: “ok termina esas tres cosas con sub agentes en paralelo y vamos a commitear y pushear en github”. Both prior workers reached terminal startup timeouts with zero turns/tool calls; no native Agent fallback was available in tool discovery. Rechecked the feature branch, absence of Go changes, and push destination `GhandyP/47-review-sentiment`. Parallelize only independently testable disjoint work when a qualified runner is available; verification and review gates still apply.
- L20, the read-only probe `mx2fo6xl-2-byiv` successfully opened `README.md` and reported its first heading. Subagent launch was not universally broken at probe time; the earlier writer failure remains unexplained. No Go implementation was produced.
- L21, user requested publishing the current state now: “commitea y puchea todo de vli gh y git”. Publish the design and ODD checkpoint on the existing feature branch without marking implementation or final delivery complete.
