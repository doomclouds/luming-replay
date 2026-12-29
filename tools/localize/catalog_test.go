package main

import (
	"bytes"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/doomclouds/luming-replay/internal/locales"
)

const english = `{"@@locale":"en","title":"Clip","mark":"{note} at {position}"}`
const chinese = `{"@@locale":"zh-Hans","title":"片段","mark":"{position} 处的 {note}"}`

func fixtures(en, zh string) fstest.MapFS {
	return fstest.MapFS{
		"en.json":      {Data: []byte(en)},
		"zh-Hans.json": {Data: []byte(zh)},
	}
}

func TestCatalogSync(t *testing.T) {
	if err := update("../..", true); err != nil {
		t.Fatal(err)
	}
	if err := locales.Check(); err != nil {
		t.Fatal(err)
	}
	for _, tag := range locales.Languages() {
		if locales.In(tag).Tag() != tag {
			t.Fatalf("failed to resolve %q", tag)
		}
	}
}

func TestCatalogValidation(t *testing.T) {
	for _, tc := range []struct {
		label string
		text  string
	}{
		{"missing locale", `{"title":"标题","mark":"{note} {position}"}`},
		{"wrong locale", strings.Replace(chinese, "zh-Hans", "zh-CN", 1)},
		{"missing key", `{"@@locale":"zh-Hans","title":"标题"}`},
		{"extra key", strings.Replace(chinese, "{", `{"more":"更多",`, 1)},
		{"duplicate key", strings.Replace(chinese, "{", `{"title":"额外标题",`, 1)},
		{"empty", strings.Replace(chinese, "片段", "  ", 1)},
		{"wrong type", strings.Replace(chinese, `"片段"`, "42", 1)},
		{"invalid ICU", strings.Replace(chinese, "{note}", "{note", 1)},
		{"missing argument", strings.Replace(chinese, "{note}", "", 1)},
		{"unknown argument", strings.Replace(chinese, "{note}", "{other}", 1)},
		{"extra argument", strings.Replace(chinese, "{note}", "{note}{extra}", 1)},
		{"wrong kind", strings.Replace(chinese, "{note}", "{note, number}", 1)},
		{"wrong placeholder", strings.Replace(chinese, "{", `{"@mark":{"placeholders":{"note":{"type":"int"}}},`, 1)},
		{"orphan metadata", strings.Replace(chinese, "{", `{"@other":{},`, 1)},
	} {
		t.Run(tc.label, func(t *testing.T) {
			if _, err := load(fixtures(english, tc.text)); err == nil {
				t.Fatal("invalid catalog accepted")
			}
		})
	}
}

func TestLanguageFiles(t *testing.T) {
	for _, file := range []string{"en.json", "zh-Hans.json"} {
		root := fixtures(english, chinese)
		delete(root, file)
		if _, err := load(root); err == nil {
			t.Fatalf("accepted missing %s", file)
		}
	}
	root := fixtures(english, chinese)
	root["de.json"] = &fstest.MapFile{Data: []byte(`{"@@locale":"de","title":"Clip","mark":"{position} {note}"}`)}
	all, err := load(root)
	if err != nil || !slices.Contains(all.tags, "de") {
		t.Fatalf("new language rejected: %v", err)
	}
	root["de.json"].Data = []byte(`{"@@locale":"de","title":"Clip"}`)
	if _, err = load(root); err == nil {
		t.Fatal("accepted incomplete additional language")
	}
}

func TestStableBindings(t *testing.T) {
	original := binding(t, fixtures(english, chinese))
	if !bytes.Contains(original, []byte("Mark(note, position string)")) ||
		!bytes.Contains(original, []byte("Title Key = iota")) {
		t.Fatalf("unexpected bindings: %s", original)
	}
	changed := fixtures(strings.Replace(english, "Clip", "Video", 1), strings.Replace(chinese, "片段", "录屏", 1))
	if !bytes.Equal(original, binding(t, changed)) {
		t.Fatal("changed Go API after editing translations only")
	}
	if bytes.Contains(original, []byte("片段")) || bytes.Contains(original, []byte(" at ")) {
		t.Fatal("embedded translations in the Go bindings")
	}
}

func binding(t *testing.T, files fstest.MapFS) []byte {
	t.Helper()
	all, err := load(files)
	if err != nil {
		t.Fatal(err)
	}
	data, err := generate(all)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
