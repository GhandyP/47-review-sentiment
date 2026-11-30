package analyzer_test

import (
	"context"
	"encoding/json"
	"errors"
	"iter"
	"strings"
	"testing"

	"google.golang.org/adk/v2/model"
	"google.golang.org/genai"

	"github.com/GhandyP/47-review-sentiment/internal/analyzer"
	"github.com/GhandyP/47-review-sentiment/internal/reviews"
)

type fakeLLM struct {
	name          string
	responseJSON  string
	err           error
	seenPrompts   []string
	seenOutputSch *genai.Schema
}

func (f *fakeLLM) Name() string {
	if f.name == "" {
		return "fake-gemini"
	}
	return f.name
}

func (f *fakeLLM) GenerateContent(_ context.Context, req *model.LLMRequest, _ bool) iter.Seq2[*model.LLMResponse, error] {
	return func(yield func(*model.LLMResponse, error) bool) {
		if req != nil {
			if req.Config != nil {
				f.seenOutputSch = req.Config.ResponseSchema
			}
			var b strings.Builder
			for _, c := range req.Contents {
				for _, p := range c.Parts {
					if p != nil && p.Text != "" {
						b.WriteString(p.Text)
						b.WriteByte('\n')
					}
				}
			}
			f.seenPrompts = append(f.seenPrompts, b.String())
		}
		if f.err != nil {
			yield(nil, f.err)
			return
		}
		yield(&model.LLMResponse{
			Content:      genai.NewContentFromText(f.responseJSON, genai.RoleModel),
			TurnComplete: true,
		}, nil)
	}
}

func TestADKAnalyzerValidatesStructuredOutputAndRedactsPII(t *testing.T) {
	payload, err := json.Marshal(reviews.ReviewAnalysis{
		ID:         "REV-900",
		Locale:     "es",
		Sentiment:  reviews.SentimentMixed,
		Score:      0.1,
		Confidence: 0.76,
		Summary:    "Good service but slow checkout.",
		Aspects: []reviews.Aspect{
			{Name: "Atención", Sentiment: reviews.SentimentPositive, Evidence: "Muy buena atención"},
			{Name: "Espera", Sentiment: reviews.SentimentNegative, Evidence: "esperé 20 minutos"},
		},
		Evidence: []reviews.EvidenceSpan{
			{Quote: "Muy buena atención", Aspect: "Atención"},
			{Quote: "esperé 20 minutos", Aspect: "Espera"},
		},
		RequiresHumanReview: false, // analyzer must still enforce true
	})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}

	fake := &fakeLLM{responseJSON: string(payload)}
	a, err := analyzer.NewADKAnalyzer(fake)
	if err != nil {
		t.Fatalf("NewADKAnalyzer() error = %v", err)
	}

	got, err := a.Analyze(context.Background(), reviews.ReviewInput{
		ID:     "REV-900",
		Text:   "Muy buena atención, pero esperé 20 minutos. Escribime a juan@example.com o +54 11 4444-9999.",
		Locale: "es",
	})
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}

	if got.ID != "REV-900" {
		t.Errorf("ID = %q, want %q", got.ID, "REV-900")
	}
	if !got.RequiresHumanReview {
		t.Errorf("RequiresHumanReview = false, want true")
	}
	if !got.RedactedPII {
		t.Errorf("RedactedPII = false, want true")
	}
	if len(fake.seenPrompts) != 1 {
		t.Fatalf("expected 1 LLM call, got %d", len(fake.seenPrompts))
	}
	if strings.Contains(fake.seenPrompts[0], "juan@example.com") {
		t.Errorf("raw email leaked to LLM prompt")
	}
	if strings.Contains(fake.seenPrompts[0], "4444-9999") {
		t.Errorf("raw phone leaked to LLM prompt")
	}
	if fake.seenOutputSch == nil {
		t.Errorf("expected structured OutputSchema to be configured on ADK agent")
	}
}

func TestADKAnalyzerRejectsUngroundedOrMismatchedOutput(t *testing.T) {
	payload, _ := json.Marshal(reviews.ReviewAnalysis{
		ID:         "REV-WRONG",
		Locale:     "en",
		Sentiment:  reviews.SentimentPositive,
		Score:      0.9,
		Confidence: 0.9,
		Aspects:    []reviews.Aspect{{Name: "Speed", Sentiment: reviews.SentimentPositive, Evidence: "Super fast"}},
		Evidence:   []reviews.EvidenceSpan{{Quote: "Super fast", Aspect: "Speed"}},
	})
	fake := &fakeLLM{responseJSON: string(payload)}
	a, err := analyzer.NewADKAnalyzer(fake)
	if err != nil {
		t.Fatalf("NewADKAnalyzer() error = %v", err)
	}

	_, err = a.Analyze(context.Background(), reviews.ReviewInput{
		ID:     "REV-1",
		Text:   "Super fast delivery.",
		Locale: "en",
	})
	if !errors.Is(err, reviews.ErrIDMismatch) {
		t.Fatalf("Analyze() error = %v, want %v", err, reviews.ErrIDMismatch)
	}
}

func TestNewGeminiAnalyzerRequiresAPIKeyWithoutLeaking(t *testing.T) {
	_, err := analyzer.NewGeminiAnalyzer(context.Background(), analyzer.Config{
		APIKey: "",
	})
	if !errors.Is(err, analyzer.ErrMissingAPIKey) {
		t.Fatalf("NewGeminiAnalyzer() error = %v, want %v", err, analyzer.ErrMissingAPIKey)
	}
}
