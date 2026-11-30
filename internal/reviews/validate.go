package reviews

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// ValidateInput normalizes and validates a single review submission.
func ValidateInput(in ReviewInput) (NormalizedInput, error) {
	trimmedText := strings.TrimSpace(in.Text)
	if trimmedText == "" {
		return NormalizedInput{}, ErrEmptyReviewText
	}
	if utf8.RuneCountInString(trimmedText) > MaxReviewTextLength {
		return NormalizedInput{}, fmt.Errorf("%w: max %d characters", ErrReviewTooLong, MaxReviewTextLength)
	}

	id := strings.TrimSpace(in.ID)
	idProvided := id != ""
	if !idProvided {
		id = MissingReviewID
	}

	locale := normalizeLocale(in.Locale)
	redactedText, hadPII := RedactPII(trimmedText)

	return NormalizedInput{
		ID:          id,
		IDProvided:  idProvided,
		Text:        redactedText,
		Locale:      locale,
		RedactedPII: hadPII,
	}, nil
}

// ValidateAnalysis enforces the typed contract, ID preservation, closed labels,
// grounded verbatim evidence, and mandatory human-review flag.
func ValidateAnalysis(in NormalizedInput, out ReviewAnalysis) (ReviewAnalysis, error) {
	if strings.TrimSpace(out.ID) != in.ID {
		return ReviewAnalysis{}, fmt.Errorf("%w: got %q, want %q", ErrIDMismatch, out.ID, in.ID)
	}
	if !out.Sentiment.Valid() {
		return ReviewAnalysis{}, fmt.Errorf("%w: %q", ErrInvalidSentiment, out.Sentiment)
	}
	if out.Score < -1.0 || out.Score > 1.0 {
		return ReviewAnalysis{}, fmt.Errorf("%w: got %.2f", ErrScoreOutOfRange, out.Score)
	}
	if out.Confidence < 0.0 || out.Confidence > 1.0 {
		return ReviewAnalysis{}, fmt.Errorf("%w: got %.2f", ErrConfidenceOutOfRange, out.Confidence)
	}

	normalizedSource := collapseSpace(strings.ToLower(in.Text))

	cleanAspects := make([]Aspect, 0, len(out.Aspects))
	for _, a := range out.Aspects {
		if !a.Sentiment.Valid() {
			return ReviewAnalysis{}, fmt.Errorf("%w: aspect %q has %q", ErrInvalidSentiment, a.Name, a.Sentiment)
		}
		quote := strings.TrimSpace(a.Evidence)
		if quote == "" {
			return ReviewAnalysis{}, fmt.Errorf("%w: aspect %q missing evidence", ErrMissingEvidence, a.Name)
		}
		if !isGrounded(normalizedSource, quote) {
			return ReviewAnalysis{}, fmt.Errorf("%w: %q", ErrUngroundedEvidence, quote)
		}
		cleanAspects = append(cleanAspects, Aspect{
			Name:      strings.TrimSpace(a.Name),
			Sentiment: a.Sentiment,
			Evidence:  quote,
		})
	}

	cleanEvidence := make([]EvidenceSpan, 0, len(out.Evidence))
	for _, ev := range out.Evidence {
		quote := strings.TrimSpace(ev.Quote)
		if quote == "" {
			continue
		}
		if !isGrounded(normalizedSource, quote) {
			return ReviewAnalysis{}, fmt.Errorf("%w: %q", ErrUngroundedEvidence, quote)
		}
		cleanEvidence = append(cleanEvidence, EvidenceSpan{
			Quote:  quote,
			Aspect: strings.TrimSpace(ev.Aspect),
		})
	}

	// If evidence spans were omitted but aspects carry grounded quotes, derive evidence from aspects.
	if len(cleanEvidence) == 0 && len(cleanAspects) > 0 {
		for _, a := range cleanAspects {
			cleanEvidence = append(cleanEvidence, EvidenceSpan{
				Quote:  a.Evidence,
				Aspect: a.Name,
			})
		}
	}

	if len(cleanEvidence) == 0 {
		return ReviewAnalysis{}, ErrMissingEvidence
	}

	locale := strings.TrimSpace(strings.ToLower(out.Locale))
	if locale == "" {
		locale = in.Locale
	}

	out.ID = in.ID
	out.IDProvided = in.IDProvided
	out.Locale = locale
	out.Summary = strings.TrimSpace(out.Summary)
	out.Aspects = cleanAspects
	out.Evidence = cleanEvidence
	out.RequiresHumanReview = true
	out.RedactedPII = in.RedactedPII

	return out, nil
}

func normalizeLocale(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "es", "es-es", "es-ar", "es-mx", "es-co", "es-419":
		return "es"
	case "en", "en-us", "en-gb":
		return "en"
	default:
		return LocaleAuto
	}
}

func isGrounded(normalizedSource, quote string) bool {
	q := collapseSpace(strings.ToLower(quote))
	if q == "" {
		return false
	}
	return strings.Contains(normalizedSource, q)
}

func collapseSpace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
