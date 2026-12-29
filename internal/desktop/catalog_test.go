package desktop

import (
	"strings"
	"testing"
	"unicode"
)

func TestCatalogComplete(t *testing.T) {
	for key, pair := range words {
		if strings.TrimSpace(pair.en) == "" || strings.TrimSpace(pair.zh) == "" {
			t.Fatalf("missing translation: %d", key)
		}
		if strings.Count(pair.en, "%") != strings.Count(pair.zh, "%") {
			t.Fatalf("different format parameters: %v", pair)
		}
		for _, r := range pair.en {
			if unicode.Is(unicode.Han, r) {
				t.Fatalf("untranslated english: %v", pair)
			}
		}
	}
}
