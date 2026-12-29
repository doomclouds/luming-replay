package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/doomclouds/luming-replay/tools/internal/project"
)

const (
	graphClient = modulePrefix + project.DesktopEntry
	graphServer = modulePrefix + project.ServerEntry
	graphRoot   = modulePrefix + "internal/"
	graphMyGo   = "github.com/egoist/mygo"
	i18nLink    = graphMyGo + "/internal/i18nlink"
)

type dependencyGraph map[string][]string

func checkGraph(r io.Reader) error {
	scanner := bufio.NewScanner(r)
	header := nextHeader(scanner)
	for _, target := range project.Targets() {
		if header != "@"+target {
			return fmt.Errorf("architecture graph: expected %s, received %q", target, header)
		}
		graph := make(dependencyGraph)
		var err error
		header, err = graph.read(scanner)
		if err != nil {
			return fmt.Errorf("architecture graph %s: %w", target, err)
		}
		if err = graph.validate(); err != nil {
			return fmt.Errorf("architecture graph %s: %w", target, err)
		}
	}
	if header != "@end" || scanner.Scan() {
		return errors.New("architecture graph: missing end marker or unexpected data")
	}
	return scanner.Err()
}

func nextHeader(scanner *bufio.Scanner) string {
	if scanner.Scan() {
		return scanner.Text()
	}
	return ""
}

func (g dependencyGraph) read(scanner *bufio.Scanner) (string, error) {
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "@") {
			return line, nil
		}
		fields := strings.Fields(line)
		if len(fields) < 2 || fields[1] != "true" && fields[1] != "false" {
			return "", fmt.Errorf("invalid package line %q", line)
		}
		if _, exists := g[fields[0]]; exists {
			return "", fmt.Errorf("duplicate package %s", fields[0])
		}
		g[fields[0]] = nil
		if fields[1] == "false" {
			g[fields[0]] = fields[2:]
		}
	}
	return "", errors.Join(errors.New("incomplete dependency graph"), scanner.Err())
}

func (g dependencyGraph) validate() error {
	for _, entry := range project.Entries() {
		root := modulePrefix + entry
		if len(g[root]) == 0 {
			return fmt.Errorf("missing entry point %s", root)
		}
	}
	sources := slices.Sorted(maps.Keys(g))
	for _, source := range sources {
		if err := g.checkImports(source); err != nil {
			return err
		}
	}
	if shortest := g.shortestViolation(sources); len(shortest) != 0 {
		return fmt.Errorf("forbidden dependency: %s", strings.Join(shortest, " -> "))
	}
	for _, source := range sources {
		if inPackage(source, mygoPlugin) {
			return fmt.Errorf("unexpected automation package in production graph: %s", source)
		}
	}
	return nil
}

func (g dependencyGraph) shortestViolation(sources []string) []string {
	var shortest []string
	for _, source := range sources {
		if !strings.HasPrefix(source, graphRoot) && source != graphClient && source != graphServer {
			continue
		}
		path := g.violation(source)
		if len(path) != 0 && (len(shortest) == 0 || len(path) < len(shortest)) {
			shortest = path
		}
	}
	return shortest
}

func (g dependencyGraph) checkImports(source string) error {
	for _, dep := range g[source] {
		if _, ok := g[dep]; !ok {
			return fmt.Errorf("unresolved dependency %s -> %s", source, dep)
		}
	}
	return nil
}

func (g dependencyGraph) violation(source string) []string {
	queue := []string{source}
	parents := map[string]string{source: ""}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, dep := range g[current] {
			if forbiddenDependency(source, current, dep) {
				return append(dependencyPath(parents, current), dep)
			}
			if _, seen := parents[dep]; seen {
				continue
			}
			parents[dep] = current
			if len(g[dep]) > 0 {
				queue = append(queue, dep)
			}
		}
	}
	return nil
}

func dependencyPath(parents map[string]string, last string) []string {
	var path []string
	for last != "" {
		path = append(path, last)
		last = parents[last]
	}
	slices.Reverse(path)
	return path
}

func inPackage(name, root string) bool {
	return name == root || strings.HasPrefix(name, root+"/")
}

func inPackages(name string, roots ...string) bool {
	for _, root := range roots {
		if inPackage(name, root) {
			return true
		}
	}
	return false
}

func forbiddenDependency(source, current, dep string) bool {
	if inPackage(dep, mygoPlugin) {
		return true
	}
	if inPackages(dep, "database/sql", "modernc.org/sqlite") {
		return forbiddenSQL(source)
	}
	layers := project.Layers()
	from := layers[strings.TrimPrefix(source, modulePrefix)]
	if inPackage(dep, graphMyGo) {
		return forbiddenMyGo(from, current, dep)
	}
	if !strings.HasPrefix(dep, graphRoot) {
		return false
	}
	to := layers[strings.TrimPrefix(dep, modulePrefix)]
	if from == project.DesktopBootstrap && to == project.Protocol {
		return false
	}
	return !from.Allows(to)
}

func forbiddenMyGo(from project.Layer, current, dep string) bool {
	if from == project.Locales || from == project.Handoff {
		return !localeImport(current, dep)
	}
	if from == project.DesktopBootstrap {
		return false
	}
	if !from.IsDesktop() {
		return true
	}
	return !inPackage(current, graphMyGo) && !localeImport(current, dep) && !containsPath(policy(from).external, dep)
}

func localeImport(current, dep string) bool {
	return current == graphRoot+"locales" && dep == i18nLibrary || current == i18nLibrary && dep == i18nLink
}

func forbiddenSQL(source string) bool {
	if source == graphClient || source == graphServer {
		return !project.SQLite
	}
	return source != modulePrefix+project.StorageAdapter || !project.SQLite
}
