package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/GhandyP/47-review-sentiment/internal/analyzer"
	"github.com/GhandyP/47-review-sentiment/internal/web"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8080"
	}
	addr := ":" + port

	apiKey := strings.TrimSpace(os.Getenv("GOOGLE_API_KEY"))
	if apiKey == "" {
		apiKey = strings.TrimSpace(os.Getenv("GEMINI_API_KEY"))
	}
	modelName := strings.TrimSpace(os.Getenv("ADK_MODEL"))
	if modelName == "" {
		modelName = analyzer.DefaultModelName
	}

	var reviewAnalyzer analyzer.Analyzer
	if apiKey != "" {
		a, err := analyzer.NewGeminiAnalyzer(ctx, analyzer.Config{
			APIKey:    apiKey,
			ModelName: modelName,
		})
		if err != nil {
			log.Fatalf("analyzer initialization failed: %v", err)
		}
		reviewAnalyzer = a
		log.Printf("review-sentiment server ready on http://localhost:%s (model: %s)", port, modelName)
	} else {
		log.Printf("review-sentiment server starting on http://localhost:%s without GOOGLE_API_KEY/GEMINI_API_KEY (UI preview mode)", port)
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           web.NewHandler(reviewAnalyzer),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      45 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("http server error: %v", err)
	}
}
