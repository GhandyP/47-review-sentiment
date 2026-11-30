package analyzer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/llmagent"
	"google.golang.org/adk/v2/model"
	"google.golang.org/adk/v2/model/gemini"
	"google.golang.org/adk/v2/runner"
	"google.golang.org/adk/v2/session"
	"google.golang.org/genai"

	"github.com/GhandyP/47-review-sentiment/internal/reviews"
)

const (
	// DefaultModelName is the Gemini model used when ADK_MODEL is not set.
	DefaultModelName = "gemini-2.5-flash"

	appName = "review_sentiment_web"
)

var (
	ErrMissingAPIKey    = errors.New("GOOGLE_API_KEY or GEMINI_API_KEY is required")
	ErrEmptyModelOutput = errors.New("analyzer model returned empty output")
	ErrInvalidModelJSON = errors.New("analyzer model returned invalid JSON")
)

const systemInstruction = `You analyze a single customer review for a small-business owner.
Rules:
1. Preserve the exact review ID supplied in the input without altering it.
2. Classify overall sentiment using ONLY: positive, negative, neutral, mixed, or ambiguous.
3. Keep mixed or sarcastic reviews as mixed or ambiguous rather than forcing a single confident label.
4. Every aspect evidence string and every evidence quote MUST be copied verbatim from the supplied review text in its original language.
5. Do not infer facts not stated in the review, do not invent customer details, and do not suggest automatic actions against customers or employees.
6. Set requires_human_review to true.
7. Respond ONLY with JSON matching the required schema.`

// Analyzer evaluates one customer review and returns a validated, evidence-backed analysis.
type Analyzer interface {
	Analyze(ctx context.Context, input reviews.ReviewInput) (reviews.ReviewAnalysis, error)
}

// Config configures the Gemini-backed ADK analyzer.
type Config struct {
	APIKey    string
	ModelName string
}

// ADKAnalyzer runs a Google ADK LLM agent with a strict output schema and
// ephemeral in-memory sessions so no review submissions are persisted.
type ADKAnalyzer struct {
	agent agent.Agent
	seq   atomic.Uint64
}

// NewGeminiAnalyzer builds a production ADKAnalyzer backed by Gemini.
func NewGeminiAnalyzer(ctx context.Context, cfg Config) (*ADKAnalyzer, error) {
	apiKey := strings.TrimSpace(cfg.APIKey)
	if apiKey == "" {
		return nil, ErrMissingAPIKey
	}
	modelName := strings.TrimSpace(cfg.ModelName)
	if modelName == "" {
		modelName = DefaultModelName
	}

	llm, err := gemini.NewModel(ctx, modelName, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, errors.New("failed to initialize Gemini model client")
	}

	return NewADKAnalyzer(llm)
}

// NewADKAnalyzer wraps any ADK model.LLM in the structured review-sentiment agent.
func NewADKAnalyzer(llm model.LLM) (*ADKAnalyzer, error) {
	if llm == nil {
		return nil, errors.New("model.LLM is required")
	}

	a, err := llmagent.New(llmagent.Config{
		Name:         "review_sentiment_analyzer",
		Description:  "Analyzes a single customer review for sentiment, aspects, and verbatim evidence.",
		Model:        llm,
		Instruction:  systemInstruction,
		OutputSchema: reviewAnalysisSchema(),
	})
	if err != nil {
		return nil, fmt.Errorf("create ADK review agent: %w", err)
	}

	return &ADKAnalyzer{agent: a}, nil
}

// Analyze validates and redacts the review input, executes an ephemeral ADK
// agent run, and validates the structured response against the source text.
func (a *ADKAnalyzer) Analyze(ctx context.Context, input reviews.ReviewInput) (reviews.ReviewAnalysis, error) {
	norm, err := reviews.ValidateInput(input)
	if err != nil {
		return reviews.ReviewAnalysis{}, err
	}

	// Fresh in-memory session service per call ensures zero persistence across requests.
	r, err := runner.New(runner.Config{
		AppName:           appName,
		Agent:             a.agent,
		SessionService:    session.InMemoryService(),
		AutoCreateSession: true,
	})
	if err != nil {
		return reviews.ReviewAnalysis{}, fmt.Errorf("create ADK runner: %w", err)
	}

	sessionID := fmt.Sprintf("ephemeral-%d", a.seq.Add(1))
	prompt := buildPrompt(norm)
	userMsg := genai.NewContentFromText(prompt, genai.RoleUser)

	var finalText string
	for event, runErr := range r.Run(ctx, "business-owner", sessionID, userMsg, agent.RunConfig{}) {
		if runErr != nil {
			return reviews.ReviewAnalysis{}, errors.New("analysis provider request failed")
		}
		if event == nil || event.Partial || event.Content == nil {
			continue
		}
		if txt := extractText(event.Content); txt != "" {
			finalText = txt
		}
	}

	cleaned := stripJSONFences(finalText)
	if cleaned == "" {
		return reviews.ReviewAnalysis{}, ErrEmptyModelOutput
	}

	var raw reviews.ReviewAnalysis
	if err := json.Unmarshal([]byte(cleaned), &raw); err != nil {
		return reviews.ReviewAnalysis{}, ErrInvalidModelJSON
	}

	validated, err := reviews.ValidateAnalysis(norm, raw)
	if err != nil {
		return reviews.ReviewAnalysis{}, err
	}
	return validated, nil
}

func buildPrompt(in reviews.NormalizedInput) string {
	return fmt.Sprintf(
		"Review ID: %s\nLocale hint: %s\nReview text:\n%s",
		in.ID,
		in.Locale,
		in.Text,
	)
}

func extractText(c *genai.Content) string {
	var b strings.Builder
	for _, p := range c.Parts {
		if p != nil && p.Text != "" {
			b.WriteString(p.Text)
		}
	}
	return strings.TrimSpace(b.String())
}

func stripJSONFences(raw string) string {
	s := strings.TrimSpace(raw)
	if strings.HasPrefix(s, "```") {
		if idx := strings.IndexByte(s, '\n'); idx != -1 {
			s = s[idx+1:]
		}
		s = strings.TrimSuffix(s, "```")
	}
	return strings.TrimSpace(s)
}
