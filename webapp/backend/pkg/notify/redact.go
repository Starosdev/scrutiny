package notify

import (
	"errors"
	"net/url"
	"regexp"
	"strings"
)

const redacted = "***"

// minSecretLength keeps short, common words in a URL path or query readable in error messages.
const minSecretLength = 6

var urlPattern = regexp.MustCompile(`[a-zA-Z][a-zA-Z0-9+.-]*://[^\s"'<>]+`)

// logURL returns the part of a notification URL that is safe to log: the service type, and the host
// for web and SMTP targets. Other services can carry their token in any part of the URL, host included.
// It hides more than MaskNotifyUrl, which keeps enough for an admin to recognize the entry in the UI.
func logURL(rawURL string) string {
	prefix := ""
	if IsAppriseURL(rawURL) {
		prefix = AppriseURLPrefix
	}
	scheme, _, found := strings.Cut(StripApprisePrefix(rawURL), "://")
	if !found {
		return prefix + redacted
	}
	switch scheme {
	case "http", "https", "smtp":
		if parsed, err := url.Parse(StripApprisePrefix(rawURL)); err == nil && parsed.Host != "" {
			return prefix + scheme + "://" + parsed.Host + "/" + redacted
		}
	}
	return prefix + scheme + "://" + redacted
}

func logURLs(rawURLs []string) []string {
	safe := make([]string, len(rawURLs))
	for i, u := range rawURLs {
		safe[i] = logURL(u)
	}
	return safe
}

type redactedError struct {
	message string
	err     error
}

func (e *redactedError) Error() string { return e.message }
func (e *redactedError) Unwrap() error { return e.err }

// redactError hides URLs, and the secret parts of rawURL, in the message of an error from sending to
// rawURL. The original error stays available to errors.Is and errors.As.
func redactError(rawURL string, err error) error {
	if err == nil {
		return nil
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) && urlErr.Op == "parse" {
		// A parse error quotes the piece it could not read, which can be part of a password.
		return &redactedError{message: "the notification URL is not valid", err: err}
	}
	message := urlPattern.ReplaceAllStringFunc(err.Error(), logURL)
	for _, secret := range urlSecrets(StripApprisePrefix(rawURL)) {
		if len(secret) >= minSecretLength {
			message = strings.ReplaceAll(message, secret, redacted)
		}
	}
	return &redactedError{message: message, err: err}
}

// urlSecrets lists the parts of a notification URL that can be a credential.
func urlSecrets(rawURL string) []string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		// For example tgram://<bot id>:<token>/<chat>, where the token is not a valid port.
		_, rest, _ := strings.Cut(rawURL, "://")
		return strings.FieldsFunc(rest, func(r rune) bool { return strings.ContainsRune("/?&=@", r) })
	}
	password, _ := parsed.User.Password()
	secrets := []string{password}
	if parsed.Scheme == "smtp" {
		// The rest are mail addresses and options, which make delivery errors useful.
		return secrets
	}
	secrets = append(secrets, parsed.User.Username())
	secrets = append(secrets, strings.Split(parsed.Path, "/")...)
	for _, values := range parsed.Query() {
		secrets = append(secrets, values...)
	}
	switch parsed.Scheme {
	case "http", "https", "gotify", "ntfy":
	default:
		// For example pushbullet://<token>.
		if parsed.User == nil && !strings.Contains(parsed.Host, ".") {
			secrets = append(secrets, parsed.Host)
		}
	}
	return secrets
}
