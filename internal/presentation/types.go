package presentation

// Lang selects the UI language for rendered pages.
type Lang string

const (
	LangES Lang = "es"
	LangEN Lang = "en"
)

// ParseLang normalizes a query or form language value into LangES or LangEN.
func ParseLang(raw string) Lang {
	switch raw {
	case "en", "EN", "en-US", "en-GB":
		return LangEN
	default:
		return LangES
	}
}

// FormValues preserves user-entered review fields across submissions.
type FormValues struct {
	ReviewID string
	Text     string
}

// AspectView is the presentation model for a single aspect and its verbatim quote.
type AspectView struct {
	Name         string
	SentimentKey string
	Quote        string
}

// ResultView is the presentation model for a completed single-review analysis.
type ResultView struct {
	ID                  string
	IDProvided          bool
	Locale              string
	SentimentKey        string
	ScoreFormatted      string
	ConfidenceBand      string
	Summary             string
	RedactedPII         bool
	RequiresHumanReview bool
	Aspects             []AspectView
}

// PageData contains all data required to render the single-review workspace.
type PageData struct {
	Lang         Lang
	Form         FormValues
	Result       *ResultView
	ErrorMessage string
}
