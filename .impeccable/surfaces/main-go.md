---
version: 1
slug: "main-go"
primary_target: "main.go"
related_targets: []
---

# Review Sentiment — analysis workspace

## Surface
- Scope: the single-review analysis workspace served by the Go application.
- Visitor mode: Operate.
- Audience and job: a small-business owner submits one review at a time and inspects a per-review analysis.
- Success: sentiment, aspects, and quoted evidence are easy to scan; supplied identity is preserved; uncertainty is visible.
- Content: one review form and one result; any illustrative example is explicitly synthetic.
- Constraints: bilingual English/Spanish UI; Google ADK for Go with Gemini; standard web controls; no platform ingestion, trend aggregation, customer replies, or online deployment in this MVP.

## Direction contract
THESIS: Treat one customer review as a visible storefront note: an analysis never shows a conclusion without its evidence, refusing the category-default score detached from proof.
OWN-WORLD: Use bottle green (#173A33), warm paper (#F3E7C8), sign orange (#EF6D42), and market amber (#F0B84B). Painted window lettering and price-tag rhythms inform short headings, color, and moderate density; body text and all controls remain clean, high-contrast web UI.
STORY: The owner enters a review and optional ID, submits it, then reads the result. Mixed sentiment remains mixed. Each aspect stays beside the exact source-language quote that supports it; no customer action follows automatically.
FIRST VIEWPORT: At 1440×900, a dark-green header spans the page with product identity and an ES/EN control. Below it, a compact title leads into two equal work areas: review ID/text and the primary action on the left; the submitted review’s sentiment, confidence, aspects, and evidence on the right. Before submission, the result area explains the empty state. After submission, a warm-amber sentiment band leads; each evidence quote has a narrow orange stripe linking it visually to its aspect. On mobile the form precedes the result, with no horizontal overflow.
FORM: “Vidriera de barrio,” assigned direction, candidate 4 of 7 grounded candidates; `seed:363f53b0c46af827`. Build code-led in the composition of `.impeccable/mocks/decision/assigned.html`; the world contributes type, palette, density, and the evidence stripe, never the controls or navigation.
FINISH: unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance

## Open decisions
- Exact handling of missing review IDs and locales belongs to the analyzer contract and must be covered by tests.
- Public deployment and review history remain out of MVP scope.
