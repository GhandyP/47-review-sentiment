package analyzer

import (
	"google.golang.org/genai"

	"github.com/GhandyP/47-review-sentiment/internal/reviews"
)

func sentimentEnum() []string {
	return []string{
		string(reviews.SentimentPositive),
		string(reviews.SentimentNegative),
		string(reviews.SentimentNeutral),
		string(reviews.SentimentMixed),
		string(reviews.SentimentAmbiguous),
	}
}

func reviewAnalysisSchema() *genai.Schema {
	return &genai.Schema{
		Type: genai.TypeObject,
		Properties: map[string]*genai.Schema{
			"id": {
				Type:        genai.TypeString,
				Description: "Exact review ID supplied in the input.",
			},
			"locale": {
				Type:        genai.TypeString,
				Description: "Detected language code of the review text (for example 'es' or 'en').",
			},
			"sentiment": {
				Type:        genai.TypeString,
				Enum:        sentimentEnum(),
				Description: "Overall sentiment label; use 'mixed' or 'ambiguous' when signals conflict or sarcasm is uncertain.",
			},
			"score": {
				Type:        genai.TypeNumber,
				Description: "Numeric sentiment score between -1.0 (very negative) and 1.0 (very positive).",
			},
			"confidence": {
				Type:        genai.TypeNumber,
				Description: "Confidence score between 0.0 and 1.0.",
			},
			"summary": {
				Type:        genai.TypeString,
				Description: "Short, factual summary grounded only in the review text; never recommend automatic customer or employee actions.",
			},
			"aspects": {
				Type: genai.TypeArray,
				Items: &genai.Schema{
					Type: genai.TypeObject,
					Properties: map[string]*genai.Schema{
						"name": {
							Type:        genai.TypeString,
							Description: "Concise aspect label (e.g. Service, Wait time, Product quality).",
						},
						"sentiment": {
							Type: genai.TypeString,
							Enum: sentimentEnum(),
						},
						"evidence": {
							Type:        genai.TypeString,
							Description: "Exact verbatim quote copied from the source review text in its original language.",
						},
					},
					Required: []string{"name", "sentiment", "evidence"},
				},
			},
			"evidence": {
				Type: genai.TypeArray,
				Items: &genai.Schema{
					Type: genai.TypeObject,
					Properties: map[string]*genai.Schema{
						"quote": {
							Type:        genai.TypeString,
							Description: "Exact verbatim quote copied from the source review text in its original language.",
						},
						"aspect": {
							Type:        genai.TypeString,
							Description: "Aspect name supported by this quote.",
						},
					},
					Required: []string{"quote"},
				},
			},
			"requires_human_review": {
				Type:        genai.TypeBoolean,
				Description: "Always true; human review is required before any action.",
			},
		},
		Required: []string{
			"id",
			"locale",
			"sentiment",
			"score",
			"confidence",
			"summary",
			"aspects",
			"evidence",
			"requires_human_review",
		},
	}
}
