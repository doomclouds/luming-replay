package main

import (
	"bytes"
	"go/parser"
	"go/token"
	"log"
	"strings"
	"testing"

	"github.com/doomclouds/luming-replay/tools/internal/project"
)

func TestLayerRegistration(t *testing.T) {
	layers := project.Layers()
	for _, entry := range project.Entries() {
		if layers[entry] == 0 {
			t.Fatalf("unregistered entry: %s", entry)
		}
	}
	if layers[project.StorageAdapter] != project.Storage || layers["internal/desktop"] != project.Desktop {
		t.Fatal("desktop and storage must have distinct roles")
	}
	if layers["internal/domain"].Allows(project.Storage) || layers["internal/desktop"].Allows(project.Transport) {
		t.Fatal("forbidden dependency is permitted")
	}
	checkDependency(t, "internal/application/probe.go", "internal/domain/unregistered", "", "L04")
	checkDependency(t, "internal/domain/unregistered/probe.go", "strings", "", "L11")
}

func TestArchitectureImports(t *testing.T) {
	cases := [][4]string{
		{"domain", "strings", "database/sql", "L01"},
		{"domain", "errors", "internal/protocol", "L02"},
		{"application", "internal/domain", "internal/" + storage, "L03"},
		{"application", "context", "net/http", "L04"},
		{"desktop", "internal/application", "internal/client/transport", "L06"},
		{storage, "internal/domain", "internal/server/api", "L08"},
		{"desktop", uiLibrary, mygoPlugin, "L12"},
	}
	if project.FullStack {
		cases = append(cases,
			[4]string{"server/api", "internal/application", "internal/" + storage, "L05"},
			[4]string{"protocol", "errors", "internal/desktop", "L07"},
			[4]string{"client/transport", "internal/protocol", "internal/server/api", "L09"},
		)
	}
	for _, tc := range cases {
		name := "internal/" + tc[0] + "/code.go"
		checkDependency(t, name, tc[1], "", "")
		checkDependency(t, name, tc[2], "", tc[3])
		checkDependency(t, name, tc[2], "renamed ", tc[3])
	}
}

func TestReplayLayers(t *testing.T) {
	const (
		av      = "internal/infrastructure/av"
		capture = "internal/infrastructure/capture"
		media   = "internal/infrastructure/media"
		handoff = "internal/infrastructure/handoff"
		purego  = "github.com/ebitengine/purego"
	)
	for _, tc := range []struct {
		source  string
		allowed []string
		denied  []string
		code    string
	}{
		{"cmd/app", []string{capture, media, handoff, "github.com/egoist/mygo/locales/zh-Hans"},
			[]string{av, purego}, "L11"},
		{"internal/domain", []string{"strings"}, []string{av, capture, media, handoff}, "L02"},
		{"internal/application", []string{"image"}, []string{av, capture, media, handoff}, "L04"},
		{"internal/desktop", []string{"github.com/egoist/mygo/i18n", "github.com/egoist/mygo/audio",
			"image", "image/color", "image/draw", "io"}, []string{av, capture, media, handoff, purego}, "L06"},
		{av, []string{"context", "os/exec", "syscall", "time"}, []string{"internal/domain", "os", capture}, "L08"},
		{capture, []string{av, "internal/domain", purego, "encoding/csv"}, []string{media, handoff, "image"}, "L08"},
		{media, []string{av, "internal/domain", "image/png", "encoding/binary"}, []string{capture, purego}, "L08"},
		{handoff, []string{"internal/domain", "image/draw", "encoding/base64", "encoding/json/jsontext", "regexp"},
			[]string{av, media, "os/exec"}, "L08"},
	} {
		name := tc.source + "/code.go"
		for _, target := range tc.allowed {
			checkDependency(t, name, target, "", "")
		}
		for _, target := range tc.denied {
			checkDependency(t, name, target, "", tc.code)
			checkDependency(t, name, target, "renamed ", tc.code)
			checkDependency(t, name, strings.ReplaceAll(target, "infrastructure/", `infrastructure\x2f`), "_ ", tc.code)
		}
	}
	checkDependency(t, "internal/domain/probe.go", "image", "", "L01")
	checkDependency(t, media+"/probe.go", "encoding/json/jsontext", "", "L08")
	checkDependency(t, "internal/desktop/view_windows.go", `internal/infrastructure\x2fmedia`, ". ", "L06")
	checkDependency(t, capture+"/native_windows.go", purego+"/internal", "wrapper ", "L08")
}

func TestLocaleLayer(t *testing.T) {
	const (
		locales = "internal/locales"
		handoff = "internal/infrastructure/handoff"
	)
	for _, source := range []string{"internal/desktop", handoff} {
		checkDependency(t, source+"/code.go", locales, "", "")
	}
	checkDependency(t, locales+"/catalog.go", i18nLibrary, "", "")
	checkDependency(t, catalogFile, "embed", "", "")
	checkDependency(t, catalogFile, "fmt", "", "")
	checkDependency(t, locales+"/catalog.go", "embed", "", "L13")
	checkDependency(t, locales+"/locale_test.go", "embed", "", "L13")
	checkDependency(t, "internal/desktop/view.go", "embed", "", "L06")
	checkDependency(t, handoff+"/mcp.go", "embed", "", "L08")
	checkDependency(t, locales+"/catalog_test.go", "testing", "", "")
	checkDependency(t, locales+"/catalog_test.go", locales, "", "")
	for _, target := range []string{graphMyGo, uiLibrary, graphMyGo + "/audio", i18nLink, "internal/domain", "os"} {
		checkDependency(t, locales+"/catalog.go", target, "", "L13")
		checkDependency(t, locales+"/catalog_windows.go", target, "alias ", "L13")
	}
	checkDependency(t, locales+"/catalog.go", `github.com/egoist/mygo\x2fui`, "_ ", "L13")
	checkDependency(t, handoff+"/mcp.go", i18nLibrary, ".", "L08")
	checkDependency(t, handoff+"/mcp.go", `github.com/egoist/mygo\x2fi18n`, "lang ", "L08")
	checkDependency(t, handoff+"/mcp.go", uiLibrary, "_ ", "L08")
	checkDependency(t, "cmd/app/main.go", locales, "", "L11")
	checkDependency(t, "internal/application/use.go", locales, "", "L04")
	checkDependency(t, "internal/domain/value.go", locales, "", "L02")
	checkDependency(t, "internal/infrastructure/media/probe.go", locales, "", "L08")
}

func TestWorkspaceLayers(t *testing.T) {
	const (
		root        = "internal/desktop"
		view        = root + "/view"
		library     = root + "/library"
		recording   = root + "/recording"
		editor      = root + "/editor"
		timeline    = editor + "/timeline"
		playback    = editor + "/playback"
		application = "internal/application"
	)
	for _, tc := range []struct {
		source  string
		allowed []string
		denied  []string
	}{
		{root, []string{view, library, recording, editor}, []string{timeline, playback}},
		{view, []string{uiLibrary}, []string{application, library, recording, editor}},
		{library, []string{view, application, i18nLibrary}, []string{recording, editor, timeline, playback}},
		{recording, []string{view, application, graphMyGo}, []string{library, editor, timeline, playback}},
		{editor, []string{view, application, timeline, playback}, []string{library, recording}},
		{timeline, []string{uiLibrary}, []string{view, application, playback, audioLibrary, graphMyGo, i18nLibrary}},
		{playback, []string{view, application, uiLibrary, audioLibrary}, []string{timeline, graphMyGo, i18nLibrary}},
	} {
		name := tc.source + "/panel.go"
		checkDependency(t, name, "internal/domain", "", "")
		checkDependency(t, name, "internal/locales", "", "")
		checkDependency(t, tc.source+"/panel_test.go", tc.source, "", "")
		for _, target := range tc.allowed {
			checkDependency(t, name, target, "", "")
		}
		for _, target := range append(tc.denied, "internal/"+storage) {
			checkDependency(t, name, target, "", "L06")
			checkDependency(t, tc.source+"/panel_windows_test.go", target, "renamed ", "L06")
			checkDependency(t, name, strings.ReplaceAll(target, "desktop/", `desktop\x2f`), "_ ", "L06")
		}
	}
	for _, target := range []string{view, library, recording, editor, timeline, playback} {
		checkDependency(t, "cmd/app/main.go", target, "alias ", "L11")
	}
	checkDependency(t, "cmd/app/main.go", root, "", "")
	checkDependency(t, editor+"/extra/panel.go", uiLibrary, "", "L11")
	checkDependency(t, timeline+"/panel.go", mygoPlugin, "_ ", "L12")
}

func TestDatabaseAdapterBoundary(t *testing.T) {
	code := "L08"
	if project.SQLite {
		code = ""
	}
	for _, target := range []string{"database/sql", "modernc.org/sqlite"} {
		checkDependency(t, "internal/"+storage+"/query.go", target, "", code)
		checkDependency(t, "internal/"+storage+"/query_test.go", target, "db ", code)
		checkDependency(t, "internal/desktop/view.go", target, "db ", "L06")
		checkDependency(t, "cmd/app/main.go", target, "", "L11")
		checkDependency(t, "internal/application/use.go", target, "driver ", "L03")
	}
	checkDependency(t, "internal/"+storage+"/query.go", "database/sql/driver", "db ", "L08")
	checkDependency(t, "internal/"+storage+"/query.go", "modernc.org/sqlite/lib", "db ", "L08")
}

func TestIndependentTestsRespectDatabaseBoundary(t *testing.T) {
	for _, name := range []string{
		"tests/integration/room_test.go", "tests/ui/form_windows_test.go", "tests/e2e/testdata/helper.go",
		"tests/testdata/fixtures.go", "tools/quality/commands.go",
	} {
		checkDependency(t, name, "database/sql", "", "L08")
		checkDependency(t, name, "database/sql/driver", ". ", "L08")
		checkDependency(t, name, "modernc.org/sqlite", "_ ", "L08")
		checkDependency(t, name, "modernc.org/sqlite/lib", "sqlite ", "L08")
		checkDependency(t, name, `database\x2fsql`, "db ", "L08")
		checkDependency(t, name, "internal/client/transport", "client ", "")
		checkDependency(t, name, "database/sqliteish", "", "")
	}
}

func TestArchitectureScope(t *testing.T) {
	checkDependency(t, "internal/domain/example_test.go", "internal/domain", "", "")
	checkDependency(t, "internal/domain/code_windows_test.go", "net/http", ". ", "L01")
	checkDependency(t, "internal/domain/code_darwin.go", "net/http", "_ ", "L01")
	checkDependency(t, "internal/domain/bridge/helper.go", "fmt", "", "L11")
	checkDependency(t, "internal/desktop/sub/view.go", "internal/"+storage, "", "L11")
	checkDependency(t, "cmd/app/bridge/main.go", "internal/desktop", "", "L11")
	checkDependency(t, "internal/desktop/.hidden.go", "internal/"+storage, "alias ", "L06")
	checkDependency(t, "internal/domain/a.go", `net\x2fhttp`, "alias ", "L01")
	checkDependency(t, "internal/application/use.go", "internal/domainextra", "alias ", "L04")
	checkDependency(t, "tests/e2e/testdata/automation.go", mygoPlugin, "_ ", "")
	checkDependency(t, "tests/e2e/testdata/helper.go", mygoPlugin, "_ ", "L12")
	checkDependency(t, "tools/quality/check.go", mygoPlugin, "_ ", "L12")
	if project.FullStack {
		checkDependency(t, "internal/server/api/view.go", "os", "", "L05")
		checkDependency(t, "internal/client/transport/client.go", "internal/server/api", "", "L09")
		return
	}
	checkDependency(t, "cmd/server/main.go", "log", "", "L11")
	checkDependency(t, "internal/server/api/view.go", "os", "", "L11")
	checkDependency(t, "internal/client/transport/client.go", "net/http", "", "L11")
}

func checkDependency(t *testing.T, name, dep, alias, code string) {
	t.Helper()
	if strings.HasPrefix(dep, "internal/") {
		dep = modulePrefix + dep
	}
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, name, "package example\nimport "+alias+"\""+dep+"\"", 0)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	ok := checkArchitecture(name, set, file, log.New(&out, "", 0))
	if ok != (code == "") || !ok && (!strings.Contains(out.String(), name+":") ||
		!strings.Contains(out.String(), "architecture "+code)) {
		t.Fatalf("import %q: expected %q, got %s", dep, code, out.String())
	}
}
