package main

import (
	"strings"
	"testing"

	"github.com/doomclouds/luming-replay/tools/internal/project"
)

const storage = "infrastructure/storage"

func graphFixture() string {
	base := graphClient + " false " + graphRoot + "desktop " + graphRoot + storage + "\n" +
		graphRoot + "desktop false " + graphRoot + "application\n" +
		graphRoot + "application false " + graphRoot + "domain\n" +
		graphRoot + storage + " false " + graphRoot + "domain\n" +
		graphRoot + "domain false fmt\nfmt true os\n"
	if !project.FullStack {
		return base
	}
	return base + graphServer + " false " + graphRoot + "server/api " + graphRoot + storage + "\n" +
		graphRoot + "server/api false " + graphRoot + "application " + graphRoot + "protocol\n" +
		graphRoot + "protocol false fmt\n"
}

func graphInput(packages string) string {
	var input []string
	for _, target := range project.Targets() {
		input = append(input, "@"+target+"\n", packages)
	}
	return strings.Join(input, "") + "@end\n"
}

func TestGraphAcceptsComposition(t *testing.T) {
	input := graphInput(graphFixture())
	for _, sample := range []string{input, strings.ReplaceAll(input, "\n", "\r\n")} {
		if err := checkGraph(strings.NewReader(sample)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestGraphRejectsIncompleteInput(t *testing.T) {
	packages := graphFixture()
	input := graphInput(packages)
	for _, sample := range []string{
		"", strings.TrimSuffix(input, "@end\n"), input + "extra\n",
		strings.Replace(input, "@darwin/arm64", "@linux/amd64", 1),
		strings.Replace(input, graphClient+" false", "other false", 1),
		strings.Replace(input, "fmt true os\n", "", 1),
		strings.Replace(input, "fmt true os\n", "fmt true\nfmt true\n", 1),
		strings.Replace(input, "fmt true os\n", "fmt malformed\n", 1),
	} {
		if err := checkGraph(strings.NewReader(sample)); err == nil {
			t.Fatal("accepted an invalid dependency graph")
		}
	}
}

func TestGraphRejectsUnlinkedAutomation(t *testing.T) {
	for _, bad := range []string{mygoPlugin, mygoPlugin + "/driver"} {
		input := graphInput(graphFixture() + bad + " false\n")
		err := checkGraph(strings.NewReader(input))
		if err == nil || !strings.Contains(err.Error(), bad) {
			t.Fatalf("unexpected graph result for %s: %v", bad, err)
		}
	}
}

func TestGraphRejectsTransitiveDependencies(t *testing.T) {
	for _, pair := range [][2]string{
		{graphClient, graphRoot + "server/api"},
		{graphServer, graphRoot + "client/transport"},
		{graphServer, graphMyGo + "/ui"},
		{graphRoot + "desktop", graphRoot + "client/transport"},
		{graphRoot + "desktop", graphRoot + storage},
		{graphRoot + "desktop", "database/sql"},
		{graphRoot + "application", "modernc.org/sqlite"},
		{graphRoot + "domain", graphRoot + "protocol"},
		{graphRoot + "protocol", graphRoot + "domain"},
		{graphRoot + "application", graphRoot + storage},
		{graphRoot + "server/api", graphRoot + storage},
		{graphRoot + storage, graphRoot + "server/api"},
		{graphRoot + "client/transport", graphRoot + "server/api"},
		{graphClient, mygoPlugin},
	} {
		source, target := pair[0], pair[1]
		graph := dependencyGraph{source: {"third/bridge"}, "third/bridge": {target}, target: nil}
		want := []string{source, "third/bridge", target}
		if got := graph.violation(source); strings.Join(got, " ") != strings.Join(want, " ") {
			t.Errorf("got %v, want %v", got, want)
		}
	}
}

func TestReplayLayersGraph(t *testing.T) {
	const (
		av      = graphRoot + "infrastructure/av"
		capture = graphRoot + "infrastructure/capture"
		media   = graphRoot + "infrastructure/media"
		handoff = graphRoot + "infrastructure/handoff"
	)
	graph := dependencyGraph{
		graphClient: {capture, media, handoff},
		capture:     {av, graphRoot + "domain"},
		media:       {av, graphRoot + "domain"},
		handoff:     {graphRoot + "domain"},
	}
	if path := graph.shortestViolation([]string{graphClient, capture, media, handoff}); len(path) != 0 {
		t.Fatalf("valid composition rejected: %v", path)
	}
	for _, source := range []string{graphRoot + "desktop", graphRoot + "application", graphRoot + "domain"} {
		for _, target := range []string{av, capture, media, handoff} {
			graph[source] = []string{"third/bridge"}
			graph["third/bridge"] = []string{target}
			if path := graph.violation(source); len(path) != 3 || path[2] != target {
				t.Fatalf("expected forbidden dependency from %s to %s, got %v", source, target, path)
			}
		}
	}
}

func TestLocaleGraph(t *testing.T) {
	const (
		locales = graphRoot + "locales"
		handoff = graphRoot + "infrastructure/handoff"
		bridge  = "third/bridge"
	)
	graph := dependencyGraph{
		graphClient: {handoff},
		handoff:     {locales},
		locales:     {i18nLibrary},
		i18nLibrary: {i18nLink},
	}
	if path := graph.shortestViolation([]string{graphClient, handoff, locales}); len(path) != 0 {
		t.Fatalf("valid locale dependency rejected: %v", path)
	}
	graph[handoff] = []string{locales, bridge}
	for _, target := range []string{i18nLibrary, i18nLink, uiLibrary, graphMyGo} {
		graph[bridge] = []string{target}
		if path := graph.violation(handoff); len(path) != 3 || path[2] != target {
			t.Fatalf("unexpected MCP dependency path for %s: %v", target, path)
		}
	}
	graph[handoff] = []string{locales}
	graph[i18nLink] = []string{bridge}
	graph[bridge] = []string{uiLibrary}
	for _, source := range []string{locales, handoff} {
		if path := graph.violation(source); len(path) == 0 || path[len(path)-1] != uiLibrary {
			t.Fatalf("indirect UI dependency escaped detection from %s: %v", source, path)
		}
	}
}

func TestWorkspaceGraph(t *testing.T) {
	const (
		root        = graphRoot + "desktop"
		view        = root + "/view"
		library     = root + "/library"
		recording   = root + "/recording"
		editor      = root + "/editor"
		timeline    = editor + "/timeline"
		playback    = editor + "/playback"
		application = graphRoot + "application"
	)
	graph := dependencyGraph{
		graphClient:           {root},
		root:                  {view, library, recording, editor},
		view:                  {graphRoot + "domain", graphRoot + "locales", uiLibrary},
		library:               {view, application},
		recording:             {view, application},
		editor:                {timeline, playback, view},
		timeline:              {graphRoot + "domain", graphRoot + "locales", uiLibrary},
		playback:              {view, application, audioLibrary, uiLibrary},
		uiLibrary:             {i18nLibrary},
		graphRoot + "locales": {i18nLibrary},
		i18nLibrary:           {i18nLink},
		application:           {graphRoot + "domain"},
	}
	sources := []string{graphClient, root, view, library, recording, editor, timeline, playback}
	if bad := graph.shortestViolation(sources); len(bad) != 0 {
		t.Fatalf("valid composition rejected: %v", bad)
	}
	for _, pair := range [][2]string{
		{view, application}, {library, recording}, {recording, library}, {editor, recording},
		{timeline, view}, {timeline, application}, {timeline, audioLibrary}, {timeline, graphMyGo},
		{playback, timeline}, {playback, graphMyGo}, {playback, library}, {library, timeline},
		{root, graphRoot + storage}, {editor, graphRoot + storage}, {view, mygoPlugin}, {application, view},
	} {
		source, target := pair[0], pair[1]
		graph[source] = []string{"third/bridge"}
		graph["third/bridge"] = []string{target}
		if path := graph.violation(source); len(path) != 3 || path[2] != target {
			t.Fatalf("forbidden dependency from %s to %s escaped detection: %v", source, target, path)
		}
	}
}

func TestGraphReportsShortestPlatformChain(t *testing.T) {
	target := graphMyGo + "/plugins/automation"
	edges := "vendor/long false vendor/next\nvendor/next false " + target + "\n" +
		"vendor/short false " + target + "\n" + target + " false\n"
	input := strings.Replace(graphInput(graphFixture()), "@end\n", edges+"@end\n", 1)
	index := strings.Index(input, "@darwin/amd64")
	input = input[:index] + strings.Replace(input[index:], graphClient+" false",
		graphClient+" false vendor/long vendor/short", 1)
	err := checkGraph(strings.NewReader(input))
	want := "darwin/amd64: forbidden dependency: " + graphClient + " -> vendor/short -> " + target
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("got %v, want %s", err, want)
	}
}
