package web_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/GhandyP/47-review-sentiment/internal/reviews"
	"github.com/GhandyP/47-review-sentiment/internal/web"
)

type stubAnalyzer struct {
	result reviews.ReviewAnalysis
	err    error
}

func (s *stubAnalyzer) Analyze(_ context.Context, _ reviews.ReviewInput) (reviews.ReviewAnalysis, error) {
	if s.err != nil {
		return reviews.ReviewAnalysis{}, s.err
	}
	return s.result, nil
}

func TestHomeBilingualAndSecurityHeaders(t *testing.T) {
	handler := web.NewHandler(&stubAnalyzer{})

	tests := []struct {
		name     string
		target   string
		wantText string
	}{
		{name: "spanish default", target: "/", wantText: "Entendé qué cuenta cada reseña"},
		{name: "english toggle", target: "/?lang=en", wantText: "Understand what each review says"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.target, nil)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
			}
			if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
				t.Errorf("X-Content-Type-Options = %q, want nosniff", got)
			}
			if !strings.Contains(rec.Body.String(), tt.wantText) {
				t.Errorf("body missing %q", tt.wantText)
			}
		})
	}
}

func TestAnalyzeSuccessPreservesIDAndQuotes(t *testing.T) {
	stub := &stubAnalyzer{
		result: reviews.ReviewAnalysis{
			ID:                  "REV-204",
			IDProvided:          true,
			Locale:              "es",
			Sentiment:           reviews.SentimentMixed,
			Score:               0.15,
			Confidence:          0.74,
			Summary:             "Good attention paired with long wait.",
			RequiresHumanReview: true,
			Aspects: []reviews.Aspect{
				{Name: "Atención", Sentiment: reviews.SentimentPositive, Evidence: "Muy buena atención"},
				{Name: "Espera", Sentiment: reviews.SentimentNegative, Evidence: "esperé 20 minutos"},
			},
			Evidence: []reviews.EvidenceSpan{
				{Quote: "Muy buena atención", Aspect: "Atención"},
				{Quote: "esperé 20 minutos", Aspect: "Espera"},
			},
		},
	}
	handler := web.NewHandler(stub)

	form := url.Values{
		"lang":        {"es"},
		"review_id":   {"REV-204"},
		"review_text": {"Muy buena atención, pero esperé 20 minutos."},
	}
	req := httptest.NewRequest(http.MethodPost, "/analyze", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	body := rec.Body.String()
	for _, want := range []string{
		"REV-204",
		"Mixta",
		"Muy buena atención",
		"esperé 20 minutos",
		"0.15",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("response body missing %q", want)
		}
	}
}

func TestAnalyzeErrorStates(t *testing.T) {
	tests := []struct {
		name       string
		analyzer   *stubAnalyzer
		nilClient  bool
		form       url.Values
		wantStatus int
		wantText   string
		forbidText string
	}{
		{
			name:     "empty review text in english",
			analyzer: &stubAnalyzer{},
			form: url.Values{
				"lang":        {"en"},
				"review_id":   {"REV-1"},
				"review_text": {"   "},
			},
			wantStatus: http.StatusBadRequest,
			wantText:   "Please paste a customer review before analyzing.",
		},
		{
			name:      "missing api key configuration",
			nilClient: true,
			form: url.Values{
				"lang":        {"es"},
				"review_text": {"Excelente servicio."},
			},
			wantStatus: http.StatusServiceUnavailable,
			wantText:   "GOOGLE_API_KEY",
		},
		{
			name:     "provider failure does not leak raw error internals",
			analyzer: &stubAnalyzer{err: errors.New("secret-upstream-token-leak")},
			form: url.Values{
				"lang":        {"en"},
				"review_text": {"Good bread, slow register."},
			},
			wantStatus: http.StatusBadGateway,
			wantText:   "Could not complete a grounded analysis",
			forbidText: "secret-upstream-token-leak",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var h http.Handler
			if tt.nilClient {
				h = web.NewHandler(nil)
			} else {
				h = web.NewHandler(tt.analyzer)
			}
			req := httptest.NewRequest(http.MethodPost, "/analyze", strings.NewReader(tt.form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			body := rec.Body.String()
			if !strings.Contains(body, tt.wantText) {
				t.Errorf("body missing %q", tt.wantText)
			}
			if tt.forbidText != "" && strings.Contains(body, tt.forbidText) {
				t.Errorf("body leaked forbidden text %q", tt.forbidText)
			}
		})
	}
}

func TestHealthEndpoint(t *testing.T) {
	handler := web.NewHandler(nil)
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if !strings.Contains(rec.Body.String(), `"ok"`) {
		t.Errorf("unexpected healthz body: %q", rec.Body.String())
	}
}
