package desktop

import (
	"strings"
	"testing"

	"github.com/doomclouds/luming-replay/internal/desktop/view"
	"github.com/doomclouds/luming-replay/internal/locales"
)

func TestCatalogComplete(t *testing.T) {
	for _, tag := range locales.Languages() {
		language := locales.In(tag)
		if language.Tag() != tag || language.Text(locales.LanguageName) == "" {
			t.Fatal(tag)
		}
		sample := "ref: 界面 <一> {name} 100%"
		text := language.PinPrompt(sample, "28%, 70%")
		if !strings.Contains(text, sample) || !strings.Contains(text, "28%, 70%") {
			t.Fatal(text)
		}
		if language.Text(locales.ImportVideo) == "" {
			t.Fatal("missing primary action")
		}
	}
	if locales.In("en-US").Tag() != "en" || locales.In("zh_CN.UTF-8").Tag() != "zh-Hans" {
		t.Fatal("system language matching failed")
	}
	if locales.In("und").Tag() != "en" {
		t.Fatal("unexpected base language")
	}
}

func TestTranslationSteadyState(t *testing.T) {
	s := view.NewHost()
	defer s.Close()
	s.SetLocale("zh-Hans")
	value := s.T(locales.ImportVideo)
	n := testing.AllocsPerRun(1000, func() {
		if s.T(locales.ImportVideo) != value {
			t.Fatal("language drift")
		}
	})
	if n != 0 {
		t.Fatalf("unexpected allocations per cached caption: %v", n)
	}
}
