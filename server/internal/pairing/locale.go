package pairing

import "strings"

func pairingPageLanguage(acceptLanguage string) (lang, direction string) {
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(acceptLanguage)), "ar") {
		return "ar", "rtl"
	}
	return "en", "ltr"
}
