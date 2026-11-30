package web

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/GhandyP/47-review-sentiment/internal/analyzer"
	"github.com/GhandyP/47-review-sentiment/internal/presentation"
	"github.com/GhandyP/47-review-sentiment/internal/reviews"
)

const (
	maxFormBytes    = 64 << 10 // 64 KiB
	analyzeTimeout  = 30 * time.Second
)

// Server serves the bilingual single-review sentiment web workspace.
type Server struct {
	analyzer analyzer.Analyzer
	mux      *http.ServeMux
}

// NewHandler constructs the HTTP handler for the review sentiment workspace.
// Passing a nil analyzer is allowed so the UI can still render and inform the
// user when Gemini credentials are not configured.
func NewHandler(a analyzer.Analyzer) http.Handler {
	s := &Server{
		analyzer: a,
		mux:      http.NewServeMux(),
	}
	s.mux.HandleFunc("GET /{$}", s.handleHome)
	s.mux.HandleFunc("POST /analyze", s.handleAnalyze)
	s.mux.HandleFunc("GET /healthz", s.handleHealth)
	return securityHeaders(s.mux)
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	lang := presentation.ParseLang(r.URL.Query().Get("lang"))
	renderPage(w, http.StatusOK, presentation.PageData{
		Lang: lang,
	})
}

func (s *Server) handleAnalyze(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxFormBytes)
	if err := r.ParseForm(); err != nil {
		renderPage(w, http.StatusBadRequest, presentation.PageData{
			Lang:         presentation.LangES,
			ErrorMessage: localizedError(presentation.LangES, errInvalidForm),
		})
		return
	}

	lang := presentation.ParseLang(r.FormValue("lang"))
	reviewID := strings.TrimSpace(r.FormValue("review_id"))
	reviewText := r.FormValue("review_text")

	formValues := presentation.FormValues{
		ReviewID: reviewID,
		Text:     reviewText,
	}

	norm, err := reviews.ValidateInput(reviews.ReviewInput{
		ID:   reviewID,
		Text: reviewText,
	})
	if err != nil {
		renderPage(w, http.StatusBadRequest, presentation.PageData{
			Lang:         lang,
			Form:         formValues,
			ErrorMessage: localizedError(lang, err),
		})
		return
	}
	if norm.RedactedPII {
		formValues.Text = norm.Text
	}

	if s.analyzer == nil {
		renderPage(w, http.StatusServiceUnavailable, presentation.PageData{
			Lang:         lang,
			Form:         formValues,
			ErrorMessage: localizedError(lang, analyzer.ErrMissingAPIKey),
		})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), analyzeTimeout)
	defer cancel()

	analysis, err := s.analyzer.Analyze(ctx, reviews.ReviewInput{
		ID:   reviewID,
		Text: reviewText,
	})
	if err != nil {
		status := http.StatusBadGateway
		if errors.Is(err, reviews.ErrEmptyReviewText) || errors.Is(err, reviews.ErrReviewTooLong) {
			status = http.StatusBadRequest
		}
		renderPage(w, status, presentation.PageData{
			Lang:         lang,
			Form:         formValues,
			ErrorMessage: localizedError(lang, err),
		})
		return
	}

	renderPage(w, http.StatusOK, presentation.PageData{
		Lang:   lang,
		Form:   formValues,
		Result: toResultView(analysis),
	})
}

func toResultView(a reviews.ReviewAnalysis) *presentation.ResultView {
	aspects := make([]presentation.AspectView, 0, len(a.Aspects))
	for _, asp := range a.Aspects {
		aspects = append(aspects, presentation.AspectView{
			Name:         asp.Name,
			SentimentKey: string(asp.Sentiment),
			Quote:        asp.Evidence,
		})
	}
	if len(aspects) == 0 && len(a.Evidence) > 0 {
		for _, ev := range a.Evidence {
			name := ev.Aspect
			if name == "" {
				name = "Evidence"
			}
			aspects = append(aspects, presentation.AspectView{
				Name:         name,
				SentimentKey: string(a.Sentiment),
				Quote:        ev.Quote,
			})
		}
	}
	return &presentation.ResultView{
		ID:                  a.ID,
		IDProvided:          a.IDProvided,
		Locale:              a.Locale,
		SentimentKey:        string(a.Sentiment),
		ScoreFormatted:      fmt.Sprintf("%.2f", a.Score),
		ConfidenceBand:      string(a.ConfidenceBand()),
		Summary:             a.Summary,
		RedactedPII:         a.RedactedPII,
		RequiresHumanReview: a.RequiresHumanReview,
		Aspects:             aspects,
	}
}

func renderPage(w http.ResponseWriter, status int, data presentation.PageData) {
	var buf bytes.Buffer
	if err := presentation.Render(&buf, data); err != nil {
		http.Error(w, "internal rendering error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(buf.Bytes())
}

var errInvalidForm = errors.New("invalid form submission")

func localizedError(lang presentation.Lang, err error) string {
	if lang == presentation.LangEN {
		switch {
		case errors.Is(err, reviews.ErrEmptyReviewText):
			return "Please paste a customer review before analyzing."
		case errors.Is(err, reviews.ErrReviewTooLong):
			return fmt.Sprintf("Review text is too long (maximum %d characters).", reviews.MaxReviewTextLength)
		case errors.Is(err, analyzer.ErrMissingAPIKey):
			return "Gemini analyzer is not configured. Set GOOGLE_API_KEY (or GEMINI_API_KEY) and restart the server."
		case errors.Is(err, errInvalidForm):
			return "The submitted form could not be read. Please try again."
		default:
			return "Could not complete a grounded analysis for this review. Please try again."
		}
	}

	switch {
	case errors.Is(err, reviews.ErrEmptyReviewText):
		return "Pegá el texto de una reseña antes de analizar."
	case errors.Is(err, reviews.ErrReviewTooLong):
		return fmt.Sprintf("El texto de la reseña es demasiado largo (máximo %d caracteres).", reviews.MaxReviewTextLength)
	case errors.Is(err, analyzer.ErrMissingAPIKey):
		return "El analizador de Gemini no está configurado. Definí GOOGLE_API_KEY (o GEMINI_API_KEY) y reiniciá el servidor."
	case errors.Is(err, errInvalidForm):
		return "No se pudo leer el formulario enviado. Intentá nuevamente."
	default:
		return "No se pudo completar un análisis respaldado por evidencia para esta reseña. Intentá nuevamente."
	}
}
