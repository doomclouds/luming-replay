package main

import (
	"bufio"
	"encoding/json/v2"
	"errors"
	"fmt"
	"go/token"
	"io"
	"io/fs"
	"strings"

	"github.com/doomclouds/luming-replay/tools/internal/project"
)

const modulePrefix = project.Module + "/"
const e2ePackage = modulePrefix + project.E2E

type testEvent struct {
	Action, Package, Test string
}

func requiredTests(data []byte) (map[string][]string, error) {
	var required map[string][]string
	if err := json.Unmarshal(data, &required); err != nil {
		return nil, fmt.Errorf("invalid required-tests.json: %w", err)
	}
	if len(required) < 2 || len(required[e2ePackage]) == 0 {
		return nil, errors.New("required-tests.json must include E2E and other test packages")
	}
	for pkg, names := range required {
		if !fs.ValidPath(pkg) || !strings.HasPrefix(pkg, modulePrefix) || len(names) == 0 {
			return nil, fmt.Errorf("invalid required test package %q", pkg)
		}
		if err := validateNames(pkg, names); err != nil {
			return nil, err
		}
	}
	return required, nil
}

func validateNames(pkg string, names []string) error {
	seen := make(map[string]bool)
	for _, name := range names {
		top, _, _ := strings.Cut(name, "/")
		valid := strings.HasPrefix(top, "Test") || strings.HasPrefix(top, "Fuzz")
		if pkg == e2ePackage {
			valid = strings.HasPrefix(top, "Test")
		}
		if !valid || !token.IsIdentifier(top) || !fs.ValidPath(name) || seen[name] {
			return fmt.Errorf("%s: invalid or duplicate required test %q", pkg, name)
		}
		seen[name] = true
	}
	return nil
}

func checkInventory(output io.Reader, names []string) error {
	found := make(map[string]bool)
	scanner := bufio.NewScanner(output)
	for scanner.Scan() {
		found[scanner.Text()] = true
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	for _, name := range names {
		top, _, _ := strings.Cut(name, "/")
		if !found[top] {
			return fmt.Errorf("%s: missing E2E test %s", e2ePackage, name)
		}
	}
	return nil
}

type testID struct {
	pkg, name string
}

type testResults struct {
	packages map[string]bool
	tests    map[testID]bool
}

func checkTests(output io.Reader, expected []string, required map[string][]string) error {
	if len(expected) == 0 {
		return errors.New("no test packages found")
	}
	results := testResults{make(map[string]bool), make(map[testID]bool)}
	scanner := bufio.NewScanner(output)
	for scanner.Scan() {
		var event testEvent
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			return err
		}
		if err := results.record(event); err != nil {
			return err
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return results.verify(expected, required)
}

func (r testResults) record(event testEvent) error {
	if event.Action == "build-output" {
		return nil
	}
	if event.Action == "" || event.Package == "" {
		return errors.New("invalid test event")
	}
	if event.Test == "" {
		return r.recordPackage(event)
	}
	id := testID{event.Package, event.Test}
	switch event.Action {
	case "run":
		r.tests[id] = false
	case "pass":
		if _, started := r.tests[id]; !started {
			return fmt.Errorf("missing run event for %s.%s", id.pkg, id.name)
		}
		r.tests[id] = true
	case "skip", "fail":
		return fmt.Errorf("%s: %s.%s", event.Action, id.pkg, id.name)
	}
	return nil
}

func (r testResults) recordPackage(event testEvent) error {
	switch event.Action {
	case "start":
		r.packages[event.Package] = false
	case "pass":
		if _, exists := r.packages[event.Package]; !exists {
			return fmt.Errorf("missing package start for %s", event.Package)
		}
		r.packages[event.Package] = true
	case "skip":
		delete(r.packages, event.Package)
	case "fail", "build-fail":
		return fmt.Errorf("failed %s", event.Package)
	}
	return nil
}

func (r testResults) verify(expected []string, required map[string][]string) error {
	passed := make(map[string]bool)
	for id, success := range r.tests {
		if !success || !r.packages[id.pkg] {
			return fmt.Errorf("incomplete results for %s.%s", id.pkg, id.name)
		}
		passed[id.pkg] = true
	}
	for pkg, success := range r.packages {
		if !success {
			return fmt.Errorf("incomplete results for %s", pkg)
		}
	}
	for _, pkg := range expected {
		if !passed[pkg] {
			return fmt.Errorf("no tests passed in %s", pkg)
		}
	}
	return r.verifyRequired(required)
}

func (r testResults) verifyRequired(required map[string][]string) error {
	for pkg, names := range required {
		for _, name := range names {
			top, _, _ := strings.Cut(name, "/")
			if !r.tests[testID{pkg, name}] || !r.tests[testID{pkg, top}] {
				return fmt.Errorf("missing required test %s.%s", pkg, name)
			}
		}
	}
	return nil
}
