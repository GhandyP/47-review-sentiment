package presentation

type uiCopy struct {
	PageTitle        string
	BrandSub         string
	Headline         string
	Subheadline      string
	ModeBadge        string
	FormEyebrow      string
	FormHeading      string
	IDLabel          string
	IDPlaceholder    string
	TextLabel        string
	TextPlaceholder  string
	SubmitButton     string
	ExampleButton    string
	EmptyEyebrow     string
	EmptyHeading     string
	EmptyExplain     string
	ResultHeading    string
	ResultEyebrow    string
	NoIDBadge        string
	LocaleLabel      string
	ScoreLabel       string
	PIINotice        string
	SafetyNotice     string
	DemoTag          string
	DemoSentiment    string
	DemoConfidence   string
	DemoAspect1      string
	DemoQuote1       string
	DemoAspect2      string
	DemoQuote2       string
	DemoSampleID     string
	DemoSampleText   string
	ConfidencePrefix string
}

func copyFor(lang Lang) uiCopy {
	if lang == LangEN {
		return uiCopy{
			PageTitle:        "Review Sentiment — Vidriera",
			BrandSub:         "/ VIDRIERA",
			Headline:         "Understand what each review says",
			Subheadline:      "A clear reading, with the evidence in plain sight.",
			ModeBadge:        "SINGLE REVIEW",
			FormEyebrow:      "NEW READING",
			FormHeading:      "Paste a review",
			IDLabel:          "Review ID (optional)",
			IDPlaceholder:    "e.g. REV-1042",
			TextLabel:        "Original text",
			TextPlaceholder:  "Paste one customer review here...",
			SubmitButton:     "Analyze review →",
			ExampleButton:    "Load synthetic example",
			EmptyEyebrow:     "SYNTHETIC EXAMPLE · DEMO-001",
			EmptyHeading:     "How a reading looks",
			EmptyExplain:     "Submit a review on the left to inspect its sentiment, confidence, aspects, and exact source-language quotes.",
			ResultHeading:    "Review reading",
			ResultEyebrow:    "ANALYZED REVIEW",
			NoIDBadge:        "No ID provided",
			LocaleLabel:      "Detected locale",
			ScoreLabel:       "Score",
			PIINotice:        "Personal details were redacted before analysis.",
			SafetyNotice:     "Quoted phrases support each aspect; no customer or employee action follows automatically.",
			DemoTag:          "SYNTHETIC EXAMPLE · DEMO-001",
			DemoSentiment:    "Mixed",
			DemoConfidence:   "medium confidence",
			DemoAspect1:      "Service",
			DemoQuote1:       "“Great attention at the counter”",
			DemoAspect2:      "Wait time",
			DemoQuote2:       "“waited 20 minutes to pay”",
			DemoSampleID:     "DEMO-001",
			DemoSampleText:   "Great attention at the counter; waited 20 minutes to pay.",
			ConfidencePrefix: "confidence",
		}
	}

	return uiCopy{
		PageTitle:        "Review Sentiment — Vidriera",
		BrandSub:         "/ VIDRIERA",
		Headline:         "Entendé qué cuenta cada reseña",
		Subheadline:      "Una lectura clara, con la evidencia a la vista.",
		ModeBadge:        "ANÁLISIS INDIVIDUAL",
		FormEyebrow:      "NUEVA LECTURA",
		FormHeading:      "Pegá una reseña",
		IDLabel:          "ID de reseña (opcional)",
		IDPlaceholder:    "Ej. REV-1042",
		TextLabel:        "Texto original",
		TextPlaceholder:  "Pegá acá una reseña de cliente...",
		SubmitButton:     "Analizar reseña →",
		ExampleButton:    "Cargar ejemplo sintético",
		EmptyEyebrow:     "EJEMPLO SINTÉTICO · DEMO-001",
		EmptyHeading:     "Así se ve una lectura",
		EmptyExplain:     "Enviá una reseña a la izquierda para inspeccionar su sentimiento, confianza, aspectos y citas literales en el idioma original.",
		ResultHeading:    "Lectura de la reseña",
		ResultEyebrow:    "RESEÑA ANALIZADA",
		NoIDBadge:        "Sin ID provisto",
		LocaleLabel:      "Idioma detectado",
		ScoreLabel:       "Puntaje",
		PIINotice:        "Se redactaron datos personales antes del análisis.",
		SafetyNotice:     "Las frases citadas sostienen cada aspecto; no implican una acción automática sobre clientes ni personal.",
		DemoTag:          "EJEMPLO SINTÉTICO · DEMO-001",
		DemoSentiment:    "Mixta",
		DemoConfidence:   "confianza media",
		DemoAspect1:      "Atención",
		DemoQuote1:       "“Muy buena atención”",
		DemoAspect2:      "Espera",
		DemoQuote2:       "“esperé 20 minutos para pagar”",
		DemoSampleID:     "DEMO-001",
		DemoSampleText:   "Muy buena atención; esperé 20 minutos para pagar.",
		ConfidencePrefix: "confianza",
	}
}

func sentimentLabel(lang Lang, key string) string {
	if lang == LangEN {
		switch key {
		case "positive":
			return "Positive"
		case "negative":
			return "Negative"
		case "neutral":
			return "Neutral"
		case "mixed":
			return "Mixed"
		case "ambiguous":
			return "Ambiguous"
		default:
			return key
		}
	}

	switch key {
	case "positive":
		return "Positiva"
	case "negative":
		return "Negativa"
	case "neutral":
		return "Neutral"
	case "mixed":
		return "Mixta"
	case "ambiguous":
		return "Ambigua"
	default:
		return key
	}
}

func confidenceLabel(lang Lang, band string) string {
	if lang == LangEN {
		switch band {
		case "high":
			return "high confidence"
		case "medium":
			return "medium confidence"
		default:
			return "low confidence"
		}
	}

	switch band {
	case "high":
		return "confianza alta"
	case "medium":
		return "confianza media"
	default:
		return "confianza baja"
	}
}
