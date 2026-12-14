package modules

import (
	"net/url"
	"strings"
)

// validButtonURL reports whether value is a safe absolute HTTPS URL that can
// be used as a Telegram inline keyboard button destination.
func validButtonURL(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" || strings.ContainsAny(value, "\r\n\t ") {
		return false
	}

	u, err := url.Parse(value)
	if err != nil {
		return false
	}
	return u.IsAbs() && strings.EqualFold(u.Scheme, "https") && u.Hostname() != "" && u.User == nil
}
