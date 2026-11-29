# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Stack

A monolithic Go web app using `net/http`, Go HTML templates, and minimal JavaScript, with Google ADK for Go and Gemini for analysis. The public GitHub repository hosts source only; online deployment is not part of this MVP.

## Users

The primary user is a small-business owner reviewing customer feedback to understand what customers are saying.

## Product Purpose

Let a business owner submit one customer review at a time and inspect a per-review sentiment and aspect analysis grounded in evidence from that text.

## Positioning

The analysis keeps the original review identity and shows evidence for its conclusions, rather than presenting unsupported customer claims.

## Operating Context

The owner pastes one review into a web form, submits it for analysis, and reviews the result before deciding whether any follow-up is appropriate. The interface is bilingual in English and Spanish. Evidence quotations remain in the source review's language.

## Capabilities and Constraints

- Analyze supplied review text for sentiment, aspects, and evidence; represent mixed or ambiguous sentiment rather than forcing a single confident conclusion.
- Preserve a supplied review ID and avoid inferring facts not stated in the review.
- The MVP handles one review per submission. It does not ingest reviews from a platform, aggregate trends, or respond to customers.
- Analysis is decision support only. Do not trigger customer or employee actions automatically; protect personal details in the handling and presentation of review text.
- Use Google ADK for Go with Gemini. The exact model/configuration and behavior when a review ID or locale is absent are implementation details to document and test.
- No online deployment or review-history feature is included in this MVP.

## Evidence on Hand

The repository contains only the existing `README.md` and a thin `main.go` entry point as product evidence. No real review dataset, customer testimonials, business logo, or approved brand assets were provided; do not invent them. Any illustrative review shown in the interface must be clearly labeled synthetic.

## Product Principles

- Keep every conclusion traceable to the submitted text.
- Preserve review identity and source-language evidence.
- Represent uncertainty honestly.
- Treat analysis as support for a human decision, never an automatic action.
