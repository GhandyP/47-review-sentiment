package presentation

import (
	"embed"
	"html/template"
	"io"
)

//go:embed templates/index.html
var templateFS embed.FS

var pageTmpl = template.Must(template.ParseFS(templateFS, "templates/index.html"))

type templateContext struct {
	Lang            Lang
	IsES            bool
	IsEN            bool
	Copy            uiCopy
	Form            FormValues
	Result          *ResultView
	ErrorMessage    string
	SentimentText   string
	ConfidenceText  string
	AspectSentLabel map[string]string
}

// Render writes the complete bilingual Vidriera HTML page to w.
func Render(w io.Writer, data PageData) error {
	lang := ParseLang(string(data.Lang))
	ctx := templateContext{
		Lang:         lang,
		IsES:         lang == LangES,
		IsEN:         lang == LangEN,
		Copy:         copyFor(lang),
		Form:         data.Form,
		Result:       data.Result,
		ErrorMessage: data.ErrorMessage,
		AspectSentLabel: map[string]string{
			"positive":  sentimentLabel(lang, "positive"),
			"negative":  sentimentLabel(lang, "negative"),
			"neutral":   sentimentLabel(lang, "neutral"),
			"mixed":     sentimentLabel(lang, "mixed"),
			"ambiguous": sentimentLabel(lang, "ambiguous"),
		},
	}
	if data.Result != nil {
		ctx.SentimentText = sentimentLabel(lang, data.Result.SentimentKey)
		ctx.ConfidenceText = confidenceLabel(lang, data.Result.ConfidenceBand)
	}
	return pageTmpl.Execute(w, ctx)
}
