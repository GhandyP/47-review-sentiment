package reviews

import "errors"

// Closed sentiment label vocabulary.
type Sentiment string

const (
	SentimentPositive  Sentiment = "positive"
	SentimentNegative  Sentiment = "negative"
	SentimentNeutral   Sentiment = "neutral"
	SentimentMixed     Sentiment = "mixed"
	SentimentAmbiguous Sentiment = "ambiguous"
)

// ConfidenceBand classifies a numeric confidence score for display.
type ConfidenceBand string

const (
	ConfidenceLow    ConfidenceBand = "low"
	ConfidenceMedium ConfidenceBand = "medium"
	ConfidenceHigh   ConfidenceBand = "high"
)

const (
	// MissingReviewID is assigned when the user submits a review without an ID.
	MissingReviewID = "NO-ID"
	// LocaleAuto is assigned when the input locale is absent or unrecognized.
	LocaleAuto = "auto"
	// MaxReviewTextLength caps single-review input length.
	MaxReviewTextLength = 4000
)

var (
	ErrEmptyReviewText      = errors.New("review text is required")
	ErrReviewTooLong        = errors.New("review text exceeds maximum length")
	ErrIDMismatch           = errors.New("analysis review ID does not match input ID")
	ErrInvalidSentiment     = errors.New("sentiment label is not in the closed vocabulary")
	ErrScoreOutOfRange      = errors.New("sentiment score must be between -1.0 and 1.0")
	ErrConfidenceOutOfRange = errors.New("confidence must be between 0.0 and 1.0")
	ErrMissingEvidence      = errors.New("at least one evidence quote is required")
	ErrUngroundedEvidence   = errors.New("evidence quote does not appear in the review text")
)

// ReviewInput represents a single customer review submitted for analysis.
type ReviewInput struct {
	ID     string `json:"id"`
	Text   string `json:"text"`
	Locale string `json:"locale"`
}

// NormalizedInput is the validated, PII-redacted single-review payload.
type NormalizedInput struct {
	ID          string
	IDProvided  bool
	Text        string
	Locale      string
	RedactedPII bool
}

// Aspect links a specific review topic to its sentiment and verbatim evidence.
type Aspect struct {
	Name      string    `json:"name"`
	Sentiment Sentiment `json:"sentiment"`
	Evidence  string    `json:"evidence"`
}

// EvidenceSpan holds a verbatim quote from the source review.
type EvidenceSpan struct {
	Quote  string `json:"quote"`
	Aspect string `json:"aspect,omitempty"`
}

// ReviewAnalysis is the typed, evidence-backed result for a single review.
type ReviewAnalysis struct {
	ID                  string         `json:"id"`
	IDProvided          bool           `json:"id_provided"`
	Locale              string         `json:"locale"`
	Sentiment           Sentiment      `json:"sentiment"`
	Score               float64        `json:"score"`
	Confidence          float64        `json:"confidence"`
	Summary             string         `json:"summary"`
	Aspects             []Aspect       `json:"aspects"`
	Evidence            []EvidenceSpan `json:"evidence"`
	RequiresHumanReview bool           `json:"requires_human_review"`
	RedactedPII         bool           `json:"redacted_pii"`
}

// Valid reports whether s is part of the closed sentiment vocabulary.
func (s Sentiment) Valid() bool {
	switch s {
	case SentimentPositive, SentimentNegative, SentimentNeutral, SentimentMixed, SentimentAmbiguous:
		return true
	default:
		return false
	}
}

// ConfidenceBand maps the numeric confidence [0,1] into low/medium/high.
func (a ReviewAnalysis) ConfidenceBand() ConfidenceBand {
	switch {
	case a.Confidence >= 0.8:
		return ConfidenceHigh
	case a.Confidence >= 0.5:
		return ConfidenceMedium
	default:
		return ConfidenceLow
	}
}
