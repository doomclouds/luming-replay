package main

import (
	"fmt"
	"go/format"
	"maps"
	"slices"
	"strings"

	"github.com/egoist/mygo/i18n"
)

func generate(all catalogs) ([]byte, error) {
	original := all.byTag[source]
	keys, methods, err := classify(original)
	if err != nil {
		return nil, err
	}
	out := []string{"package locales", "type Key uint16", "const ("}
	if len(keys) == 0 {
		out = append(out, "keyCount Key = 0")
	}
	for i, key := range keys {
		id := name(key)
		if i == 0 {
			id += " Key = iota"
		}
		out = append(out, id)
	}
	if len(keys) > 0 {
		out = append(out, "keyCount")
	}
	out = append(out, ")", "", "var messageKeys = [keyCount]string{")
	for _, key := range keys {
		out = append(out, fmt.Sprintf("%s: %q,", name(key), key))
	}
	out = append(out, "}", "", "var templateKeys = [...]string{")
	for _, key := range methods {
		out = append(out, fmt.Sprintf("%q,", key))
	}
	out = append(out, "}")
	for _, key := range methods {
		out = append(out, method(key, original[key].Args()))
	}
	return format.Source([]byte(strings.Join(out, "\n")))
}

func classify(original messages) ([]string, []string, error) {
	used := map[string]bool{"Key": true, "Messages": true, "Languages": true, "Tag": true, "In": true, "Text": true}
	var keys, methods []string
	for _, key := range slices.Sorted(maps.Keys(original)) {
		id := name(key)
		if used[id] {
			return nil, nil, fmt.Errorf("conflicting identifier %q", id)
		}
		used[id] = true
		if len(original[key].Args()) == 0 {
			keys = append(keys, key)
		} else {
			methods = append(methods, key)
		}
	}
	return keys, methods, nil
}

func method(key string, args []i18n.Arg) string {
	var names, values []string
	for _, arg := range args {
		names = append(names, arg.Name)
		values = append(values, fmt.Sprintf("%q: %s,", arg.Name, arg.Name))
	}
	receiver := "m"
	for slices.Contains(names, receiver) {
		receiver += "m"
	}
	return fmt.Sprintf(`
func (%s *Messages) %s(%s string) string {
    return catalog.Format(%s.tag,%q,map[string]any{
        %s
    })
}
`, receiver, name(key), strings.Join(names, ", "), receiver, key, strings.Join(values, "\n"))
}
