package classify

import "strings"

// Classification describes the risk level of an e-mail address.
type Classification string

const (
	// Safe means the address is a GitHub noreply address and reveals nothing.
	Safe Classification = "safe"
	// Warning means the address matches a well-known private e-mail provider.
	Warning Classification = "warning"
	// Info means the address domain is unknown (e.g. corporate or custom domain).
	Info Classification = "info"
)

// privateProviders lists domains commonly used for personal e-mail.
var privateProviders = []string{
	"gmail.com",
	"gmx.de", "gmx.net", "gmx.at", "gmx.ch",
	"web.de",
	"yahoo.com", "yahoo.de", "yahoo.co.uk", "yahoo.fr",
	"outlook.com", "outlook.de",
	"hotmail.com", "hotmail.de", "hotmail.co.uk", "hotmail.fr",
	"icloud.com", "me.com", "mac.com",
	"t-online.de",
	"posteo.de", "posteo.net",
	"protonmail.com", "protonmail.ch", "pm.me",
	"tutanota.com", "tuta.io",
	"mailbox.org",
	"live.com", "live.de", "live.co.uk",
	"msn.com",
	"aol.com",
	"yandex.com", "yandex.ru",
	"zoho.com",
	"fastmail.com", "fastmail.fm",
	"freenet.de",
	"arcor.de",
	"alice.de",
	"o2online.de",
	"kabelmail.de",
	"mail.com",
}

// Classify returns the risk classification for the given e-mail address.
func Classify(email string) Classification {
	lower := strings.ToLower(strings.TrimSpace(email))

	if lower == "" {
		return Info
	}

	if strings.HasSuffix(lower, "@users.noreply.github.com") {
		return Safe
	}

	at := strings.LastIndex(lower, "@")
	if at < 0 {
		return Info
	}
	domain := lower[at+1:]

	for _, p := range privateProviders {
		if domain == p {
			return Warning
		}
	}

	return Info
}

// Label returns a short human-readable label for a classification.
func Label(c Classification) string {
	switch c {
	case Safe:
		return "safe"
	case Warning:
		return "⚠  leaked"
	default:
		return "info"
	}
}
