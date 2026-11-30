package reviews

import "regexp"

var (
	emailPattern = regexp.MustCompile(`(?i)\b[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}\b`)
	phonePattern = regexp.MustCompile(`(?:\+?\d{1,3}[\s.-]?)?(?:\(?\d{2,4}\)?[\s.-]?)\d{3,4}[\s.-]\d{3,4}`)
)

// RedactPII strips email addresses and phone numbers from review text before
// sending it to an external analyzer or presenting it back to the user.
func RedactPII(text string) (string, bool) {
	redacted := false
	out := emailPattern.ReplaceAllStringFunc(text, func(string) string {
		redacted = true
		return "[REDACTED_EMAIL]"
	})
	out = phonePattern.ReplaceAllStringFunc(out, func(string) string {
		redacted = true
		return "[REDACTED_PHONE]"
	})
	return out, redacted
}
