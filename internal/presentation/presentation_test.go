package presentation_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/GhandyP/47-review-sentiment/internal/presentation"
)

func TestRenderBilingualEmptyState(t *testing.T) {
	tests := []struct {
		name         string
		lang         presentation.Lang
		wantTitle    string
		wantCTA      string
		wantDemoTag  string
		wantLangAttr string
	}{
		{
			name:         "spanish default empty state",
			lang:         presentation.LangES,
			wantTitle:    "Entendé qué cuenta cada reseña",
			wantCTA:      "Analizar reseña",
			wantDemoTag:  "EJEMPLO SINTÉTICO",
			wantLangAttr: `lang="es"`,
		},
		{
			name:         "english empty state",
			lang:         presentation.LangEN,
			wantTitle:    "Understand what each review says",
			wantCTA:      "Analyze review",
			wantDemoTag:  "SYNTHETIC EXAMPLE",
			wantLangAttr: `lang="en"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			err := presentation.Render(&buf, presentation.PageData{
				Lang: tt.lang,
			})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			html := buf.String()
			for _, want := range []string{
				tt.wantLangAttr,
				tt.wantTitle,
				tt.wantCTA,
				tt.wantDemoTag,
				"#173A33",
				"#F3E7C8",
				"#EF6D42",
				"#F0B84B",
			} {
				if !strings.Contains(strings.ToUpper(html), strings.ToUpper(want)) {
					t.Errorf("rendered HTML missing %q", want)
				}
			}
		})
	}
}

func TestRenderResultStatePreservesIDQuotesAndSafetyNotice(t *testing.T) {
	var buf bytes.Buffer
	err := presentation.Render(&buf, presentation.PageData{
		Lang: presentation.LangEN,
		Form: presentation.FormValues{
			ReviewID: "REV-509",
			Text:     "Muy buena atención; esperé 20 minutos para pagar.",
		},
		Result: &presentation.ResultView{
			ID:                  "REV-509",
			IDProvided:          true,
			Locale:              "es",
			SentimentKey:        "mixed",
			ScoreFormatted:      "+0.10",
			ConfidenceBand:      "medium",
			Summary:             "Warm counter service paired with a long checkout wait.",
			RedactedPII:         true,
			RequiresHumanReview: true,
			Aspects: []presentation.AspectView{
				{Name: "Service", SentimentKey: "positive", Quote: "Muy buena atención"},
				{Name: "Wait time", SentimentKey: "negative", Quote: "esperé 20 minutos para pagar"},
			},
		},
	})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	html := buf.String()
	for _, want := range []string{
		"REV-509",
		"Mixed",
		"medium confidence",
		"Muy buena atención",
		"esperé 20 minutos para pagar",
		"Personal details were redacted",
		"no customer or employee action follows automatically",
	} {
		if !strings.Contains(strings.ToLower(html), strings.ToLower(want)) {
			t.Errorf("result HTML missing %q", want)
		}
	}
	if strings.Contains(html, "SYNTHETIC EXAMPLE") {
		t.Errorf("result state should not show synthetic example label")
	}
}

func TestRenderErrorStateAndEscapesXSS(t *testing.T) {
	var buf bytes.Buffer
	err := presentation.Render(&buf, presentation.PageData{
		Lang: presentation.LangES,
		Form: presentation.FormValues{
			ReviewID: `<script>alert("xss")</script>`,
			Text:     `<b>malicious</b>`,
		},
		ErrorMessage: "Ingresá el texto de la reseña antes de analizar.",
	})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	html := buf.String()
	if !strings.Contains(html, `role="alert"`) {
		t.Errorf("expected accessible error alert role")
	}
	if !strings.Contains(html, "Ingresá el texto de la reseña") {
		t.Errorf("expected error message in HTML")
	}
	if strings.Contains(html, `<script>alert("xss")</script>`) {
		t.Errorf("expected HTML escaping of review ID")
	}
}
