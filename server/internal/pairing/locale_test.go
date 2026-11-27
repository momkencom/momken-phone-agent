package pairing

import "testing"

func TestPairingPageLanguageSupportsArabicAndEnglish(t *testing.T) {
	lang, direction := pairingPageLanguage("ar-YE,ar;q=0.9,en;q=0.8")
	if lang != "ar" || direction != "rtl" {
		t.Fatalf("Arabic page language = %q/%q", lang, direction)
	}
	lang, direction = pairingPageLanguage("en-US,en;q=0.9")
	if lang != "en" || direction != "ltr" {
		t.Fatalf("English page language = %q/%q", lang, direction)
	}
}
