# Design — Vidriera de barrio

## Direction

**Vidriera de barrio** (assigned direction, `seed:363f53b0c46af827`, code-led from `.impeccable/mocks/decision/assigned.html`).

- **Thesis:** Treat one customer review as a visible storefront note: an analysis never shows a conclusion without its evidence, refusing the category-default score detached from proof.
- **Visitor mode:** Operate — a small-business owner pastes one review at a time and scans sentiment, confidence, aspects, and verbatim quotes immediately.

## Palette & Tokens

| Token | Hex | Usage |
|---|---|---|
| Bottle green | `#173A33` | Header background, primary ink, secondary button border |
| Warm paper | `#F3E7C8` | Page canvas, header text, metadata pills |
| Card paper | `#FFFAF0` | Form and result panels (`border: 1px solid #D8CBA9`, `box-shadow: 0 8px 0 #E0D1AE`) |
| Sign orange | `#EF6D42` | 8px header bottom border, primary CTA button, 4px evidence quote left stripe, active language pill |
| Market amber | `#F0B84B` | Overall sentiment + confidence summary band |
| Terracotta ink | `#8A4A35` | Uppercase section eyebrows and synthetic example label |

## Layout & Responsive Behavior

- **Desktop (`> 860px`):** Full-width dark bottle-green header with `REVIEW SENTIMENT / VIDRIERA` identity and `ES | EN` toggle. Compact intro heading followed by a balanced two-column grid (`1fr 1fr`, `22px` gap): review form on the left, analysis result (or clearly labeled synthetic empty state) on the right.
- **Mobile (`<= 860px`):** Single-column layout (`1fr`) with the form preceding the result and aspect rows stacking cleanly with zero horizontal overflow.

## Accessibility & Honesty Rules

- Standard semantic HTML controls (`<form>`, `<label for>`, `<button>`, `aria-current="page"`, `role="alert"` on errors, visible `:focus-visible` outlines).
- Any illustrative review in the empty state is explicitly labeled `EJEMPLO SINTÉTICO · DEMO-001` / `SYNTHETIC EXAMPLE · DEMO-001` and disappears as soon as a real result is displayed.
- Every result renders the mandatory human-review boundary note below the quoted evidence.
