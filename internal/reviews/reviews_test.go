package reviews_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GhandyP/47-review-sentiment/internal/reviews"
)

type fixtureCase struct {
	Name     string                 `json:"name"`
	Input    reviews.ReviewInput    `json:"input"`
	Expected reviews.ReviewAnalysis `json:"expected"`
}

func TestValidateInput(t *testing.T) {
	tests := []struct {
		name           string
		input          reviews.ReviewInput
		wantErr        error
		wantID         string
		wantIDProvided bool
		wantLocale     string
		wantRedacted   bool
	}{
		{
			name: "preserves supplied id and spanish locale",
			input: reviews.ReviewInput{
				ID:     "  REV-101  ",
				Text:   "Muy buena atención en el local.",
				Locale: "ES",
			},
			wantID:         "REV-101",
			wantIDProvided: true,
			wantLocale:     "es",
		},
		{
			name: "assigns placeholder when id and locale are absent",
			input: reviews.ReviewInput{
				Text: "Quick service and fair prices.",
			},
			wantID:         reviews.MissingReviewID,
			wantIDProvided: false,
			wantLocale:     reviews.LocaleAuto,
		},
		{
			name: "redacts email and phone personal details",
			input: reviews.ReviewInput{
				ID:     "REV-PII",
				Text:   "Contact me at maria@example.com or +54 11 5555-1234 about my order.",
				Locale: "en",
			},
			wantID:         "REV-PII",
			wantIDProvided: true,
			wantLocale:     "en",
			wantRedacted:   true,
		},
		{
			name: "rejects empty review text",
			input: reviews.ReviewInput{
				ID:   "REV-EMPTY",
				Text: "   \n\t  ",
			},
			wantErr: reviews.ErrEmptyReviewText,
		},
		{
			name: "rejects review exceeding max length",
			input: reviews.ReviewInput{
				ID:   "REV-LONG",
				Text: strings.Repeat("a", reviews.MaxReviewTextLength+1),
			},
			wantErr: reviews.ErrReviewTooLong,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := reviews.ValidateInput(tt.input)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("ValidateInput() error = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("ValidateInput() unexpected error: %v", err)
			}
			if got.ID != tt.wantID {
				t.Errorf("ID = %q, want %q", got.ID, tt.wantID)
			}
			if got.IDProvided != tt.wantIDProvided {
				t.Errorf("IDProvided = %v, want %v", got.IDProvided, tt.wantIDProvided)
			}
			if got.Locale != tt.wantLocale {
				t.Errorf("Locale = %q, want %q", got.Locale, tt.wantLocale)
			}
			if got.RedactedPII != tt.wantRedacted {
				t.Errorf("RedactedPII = %v, want %v", got.RedactedPII, tt.wantRedacted)
			}
			if tt.wantRedacted {
				if strings.Contains(got.Text, "maria@example.com") {
					t.Errorf("expected email to be redacted, got %q", got.Text)
				}
				if strings.Contains(got.Text, "5555-1234") {
					t.Errorf("expected phone to be redacted, got %q", got.Text)
				}
			}
		})
	}
}

func TestValidateAnalysisFixtures(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "fixtures.json"))
	if err != nil {
		t.Fatalf("read fixtures: %v", err)
	}
	var cases []fixtureCase
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatalf("unmarshal fixtures: %v", err)
	}
	if len(cases) < 3 {
		t.Fatalf("expected at least 3 fixtures, got %d", len(cases))
	}

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			norm, err := reviews.ValidateInput(tc.Input)
			if err != nil {
				t.Fatalf("ValidateInput() error = %v", err)
			}
			got, err := reviews.ValidateAnalysis(norm, tc.Expected)
			if err != nil {
				t.Fatalf("ValidateAnalysis() error = %v", err)
			}
			if got.ID != norm.ID {
				t.Errorf("ID = %q, want %q", got.ID, norm.ID)
			}
			if !got.RequiresHumanReview {
				t.Errorf("RequiresHumanReview = false, want true")
			}
		})
	}
}

func TestValidateAnalysisRejectsInvalidOutput(t *testing.T) {
	norm, err := reviews.ValidateInput(reviews.ReviewInput{
		ID:     "REV-42",
		Text:   "Great pastries, slow checkout line.",
		Locale: "en",
	})
	if err != nil {
		t.Fatalf("ValidateInput() error = %v", err)
	}

	valid := func() reviews.ReviewAnalysis {
		return reviews.ReviewAnalysis{
			ID:         "REV-42",
			Locale:     "en",
			Sentiment:  reviews.SentimentMixed,
			Score:      0.1,
			Confidence: 0.78,
			Summary:    "Positive pastries with slow checkout.",
			Aspects: []reviews.Aspect{
				{Name: "Pastries", Sentiment: reviews.SentimentPositive, Evidence: "Great pastries"},
				{Name: "Checkout", Sentiment: reviews.SentimentNegative, Evidence: "slow checkout line"},
			},
			Evidence: []reviews.EvidenceSpan{
				{Quote: "Great pastries", Aspect: "Pastries"},
				{Quote: "slow checkout line", Aspect: "Checkout"},
			},
		}
	}

	tests := []struct {
		name    string
		mutate  func(*reviews.ReviewAnalysis)
		wantErr error
	}{
		{
			name: "mismatched review id",
			mutate: func(a *reviews.ReviewAnalysis) {
				a.ID = "REV-999"
			},
			wantErr: reviews.ErrIDMismatch,
		},
		{
			name: "invalid sentiment label",
			mutate: func(a *reviews.ReviewAnalysis) {
				a.Sentiment = "ecstatic"
			},
			wantErr: reviews.ErrInvalidSentiment,
		},
		{
			name: "invalid aspect sentiment label",
			mutate: func(a *reviews.ReviewAnalysis) {
				a.Aspects[0].Sentiment = "angry"
			},
			wantErr: reviews.ErrInvalidSentiment,
		},
		{
			name: "score out of bounds",
			mutate: func(a *reviews.ReviewAnalysis) {
				a.Score = 1.5
			},
			wantErr: reviews.ErrScoreOutOfRange,
		},
		{
			name: "confidence out of bounds",
			mutate: func(a *reviews.ReviewAnalysis) {
				a.Confidence = -0.1
			},
			wantErr: reviews.ErrConfidenceOutOfRange,
		},
		{
			name: "ungrounded evidence quote",
			mutate: func(a *reviews.ReviewAnalysis) {
				a.Evidence[0].Quote = "The manager was rude to everyone"
			},
			wantErr: reviews.ErrUngroundedEvidence,
		},
		{
			name: "ungrounded aspect evidence quote",
			mutate: func(a *reviews.ReviewAnalysis) {
				a.Aspects[0].Evidence = "Best coffee in town"
			},
			wantErr: reviews.ErrUngroundedEvidence,
		},
		{
			name: "missing evidence",
			mutate: func(a *reviews.ReviewAnalysis) {
				a.Evidence = nil
				a.Aspects = nil
			},
			wantErr: reviews.ErrMissingEvidence,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			candidate := valid()
			tt.mutate(&candidate)
			_, err := reviews.ValidateAnalysis(norm, candidate)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ValidateAnalysis() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateAnalysisForcesHumanReviewAndConfidenceBand(t *testing.T) {
	norm, err := reviews.ValidateInput(reviews.ReviewInput{
		ID:     "REV-77",
		Text:   "Good coffee, friendly staff.",
		Locale: "en",
	})
	if err != nil {
		t.Fatalf("ValidateInput() error = %v", err)
	}
	out, err := reviews.ValidateAnalysis(norm, reviews.ReviewAnalysis{
		ID:                  "REV-77",
		Locale:              "en",
		Sentiment:           reviews.SentimentPositive,
		Score:               0.85,
		Confidence:          0.88,
		Summary:             "Positive coffee and staff.",
		Aspects:             []reviews.Aspect{{Name: "Coffee", Sentiment: reviews.SentimentPositive, Evidence: "Good coffee"}},
		Evidence:            []reviews.EvidenceSpan{{Quote: "Good coffee", Aspect: "Coffee"}},
		RequiresHumanReview: false, // must be forced true
	})
	if err != nil {
		t.Fatalf("ValidateAnalysis() error = %v", err)
	}
	if !out.RequiresHumanReview {
		t.Errorf("RequiresHumanReview = false, want true")
	}
	if out.ConfidenceBand() != reviews.ConfidenceHigh {
		t.Errorf("ConfidenceBand() = %q, want %q", out.ConfidenceBand(), reviews.ConfidenceHigh)
	}
}
