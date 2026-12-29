package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"go/token"
	"io/fs"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/egoist/mygo/i18n"
)

const source = "en"

type messages map[string]*i18n.Message

type catalogs struct {
	tags  []string
	byTag map[string]messages
}

func load(root fs.FS) (catalogs, error) {
	catalog, err := i18n.NewCatalog(root, source)
	if err != nil {
		return catalogs{}, err
	}
	all := catalogs{tags: catalog.Languages(), byTag: make(map[string]messages)}
	if !slices.Contains(all.tags, "zh-Hans") {
		return catalogs{}, errors.New("missing zh-Hans.json")
	}
	for _, tag := range all.tags {
		name := tag + ".json"
		data, readErr := fs.ReadFile(root, name)
		if readErr != nil {
			return catalogs{}, readErr
		}
		entries, parseErr := parse(data, tag)
		if parseErr != nil {
			return catalogs{}, fmt.Errorf("%s: %w", name, parseErr)
		}
		all.byTag[tag] = entries
	}
	for _, tag := range all.tags[1:] {
		if err := compare(all.byTag[source], all.byTag[tag]); err != nil {
			return catalogs{}, fmt.Errorf("%s.json: %w", tag, err)
		}
	}
	return all, nil
}

func parse(data []byte, tag string) (messages, error) {
	var raw map[string]jsontext.Value
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	var locale string
	if err := json.Unmarshal(raw["@@locale"], &locale); err != nil || locale != tag {
		return nil, fmt.Errorf("expected @@locale %q", tag)
	}
	delete(raw, "@@locale")
	entries := make(messages)
	for _, key := range slices.Sorted(maps.Keys(raw)) {
		if strings.HasPrefix(key, "@") {
			continue
		}
		msg, err := readMessage(key, raw[key])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", key, err)
		}
		entries[key] = msg
	}
	if len(entries) == 0 {
		return nil, errors.New("empty catalog")
	}
	if err := checkMetadata(raw, entries); err != nil {
		return nil, err
	}
	return entries, nil
}

var identifier = regexp.MustCompile(`^[A-Za-z][a-zA-Z0-9_]*$`)

func name(key string) string {
	return strings.ToUpper(key[:1]) + key[1:]
}

func readMessage(key string, raw jsontext.Value) (*i18n.Message, error) {
	if !identifier.MatchString(key) || len(key) > 50 {
		return nil, errors.New("invalid message key")
	}
	var text string
	if err := json.Unmarshal(raw, &text); err != nil {
		return nil, err
	}
	if strings.TrimSpace(text) == "" {
		return nil, errors.New("empty message")
	}
	msg, err := i18n.ParseMessage(text)
	if err != nil {
		return nil, err
	}
	if err := checkArgs(msg.Args()); err != nil {
		return nil, err
	}
	return msg, nil
}

func checkArgs(args []i18n.Arg) error {
	if len(args) > 5 {
		return errors.New("too many arguments")
	}
	for _, arg := range args {
		if !identifier.MatchString(arg.Name) || !token.IsIdentifier(arg.Name) ||
			slices.Contains([]string{"catalog", "any", "string"}, arg.Name) {
			return fmt.Errorf("invalid argument %q", arg.Name)
		}
		if arg.Kind != "" && arg.Kind != "select" {
			return fmt.Errorf("argument %q must be a string, found %q", arg.Name, arg.Kind)
		}
	}
	return nil
}

func compare(original, translation messages) error {
	for _, key := range slices.Sorted(maps.Keys(original)) {
		translated, ok := translation[key]
		if !ok {
			return fmt.Errorf("missing message %q", key)
		}
		if !slices.Equal(signature(original[key]), signature(translated)) {
			return fmt.Errorf("%s: mismatched arguments", key)
		}
	}
	for _, key := range slices.Sorted(maps.Keys(translation)) {
		if original[key] == nil {
			return fmt.Errorf("unknown message %q", key)
		}
	}
	return nil
}

func signature(msg *i18n.Message) []i18n.Arg {
	args := msg.Args()
	slices.SortFunc(args, func(a, b i18n.Arg) int { return strings.Compare(a.Name, b.Name) })
	return args
}

type metadata struct {
	Description  string `json:"description"`
	Placeholders map[string]struct {
		Type    string `json:"type"`
		Example string `json:"example"`
	} `json:"placeholders"`
}

func checkMetadata(raw map[string]jsontext.Value, entries messages) error {
	for key, value := range raw {
		label, ok := strings.CutPrefix(key, "@")
		if !ok {
			continue
		}
		msg := entries[label]
		if msg == nil || value.Kind() != '{' {
			return fmt.Errorf("unknown or invalid metadata %q", key)
		}
		var meta metadata
		if err := json.Unmarshal(value, &meta, json.RejectUnknownMembers(true)); err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
		for arg, placeholder := range meta.Placeholders {
			if !slices.ContainsFunc(msg.Args(), func(a i18n.Arg) bool { return a.Name == arg }) ||
				placeholder.Type != "" && placeholder.Type != "String" {
				return fmt.Errorf("%s: invalid placeholder %q", key, arg)
			}
		}
	}
	return nil
}
