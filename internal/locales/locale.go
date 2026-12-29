package locales

import (
	"embed"
	"fmt"

	"github.com/egoist/mygo/i18n"
)

//go:embed *.json
var files embed.FS

type Messages struct {
	tag   string
	texts [keyCount]string
}

var catalog, catalogErr = i18n.NewCatalog(files, "en")
var translations, initErr = load()

func load() (map[string]*Messages, error) {
	if catalogErr != nil {
		return nil, catalogErr
	}
	all := make(map[string]*Messages)
	for _, tag := range catalog.Languages() {
		m := &Messages{tag: tag}
		for index, key := range messageKeys {
			if err := validate(tag, key); err != nil {
				return nil, err
			}
			m.texts[index] = catalog.Format(tag, key, nil)
		}
		for _, key := range templateKeys {
			if err := validate(tag, key); err != nil {
				return nil, err
			}
		}
		all[tag] = m
	}
	return all, nil
}

func validate(tag, key string) error {
	if _, language, ok := catalog.Message(tag, key); !ok || language != tag {
		return fmt.Errorf("%s.json: missing or invalid message %q", tag, key)
	}
	return nil
}

func Check() error { return initErr }

func Languages() []string {
	return catalog.Languages()
}

func In(tag string) *Messages {
	if m := translations[tag]; m != nil {
		return m
	}
	match := i18n.Match([]string{tag}, Languages())
	if m := translations[match]; m != nil {
		return m
	}
	return translations["en"]
}

func (m *Messages) Tag() string { return m.tag }

func (m *Messages) Text(key Key) string { return m.texts[key] }
