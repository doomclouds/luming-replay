package main

import (
	"go/ast"
	"go/token"
	"log"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/doomclouds/luming-replay/tools/internal/project"
)

const (
	modulePrefix   = project.Module + "/"
	mygoPlugin     = "github.com/egoist/mygo/plugins/automation"
	uiLibrary      = "github.com/egoist/mygo/ui"
	i18nLibrary    = "github.com/egoist/mygo/i18n"
	audioLibrary   = "github.com/egoist/mygo/audio"
	domainImports  = "bytes cmp crypto/rand errors fmt math slices sort strconv strings time unicode unicode/utf8"
	values         = "context encoding/hex encoding/json crypto/sha256 maps sync " + domainImports
	testImports    = "testing testing/synctest testing/fstest reflect encoding/json"
	fileImports    = "encoding/json/v2 os path/filepath io io/fs runtime " + values
	httpImports    = "encoding/json/v2 net/http net/netip net io log " + values
	windowLibrary  = "github.com/egoist/mygo " + audioLibrary + " " + i18nLibrary + " " + uiLibrary
	desktopImports = values + " image image/color image/draw io"
	imageImports   = " image image/color image/jpeg image/png"
)

type rule struct {
	code     string
	external string
	standard string
}

func policy(layer project.Layer) rule {
	switch layer {
	case project.DesktopBootstrap:
		return rule{"L11", "github.com/egoist/mygo/locales/zh-Hans", fileImports + " log syscall os/signal"}
	case project.ServerBootstrap:
		return rule{"L11", "", fileImports + " flag log net net/http os/signal syscall"}
	case project.Domain:
		return rule{"L02", "", domainImports}
	case project.Application:
		return rule{"L04", "", values + " image"}
	case project.Desktop, project.View, project.Library, project.Recording, project.Editor,
		project.Timeline, project.Playback:
		return desktopPolicies[layer]
	case project.Storage, project.AV, project.Capture, project.Media, project.Handoff, project.Locales:
		return adapterPolicies[layer]
	case project.Protocol:
		return rule{"L07", "", "context encoding/json net/netip " + domainImports}
	case project.API:
		return rule{"L05", "", httpImports}
	case project.Transport:
		return rule{"L09", "", httpImports}
	}
	return rule{"L11", "", ""}
}

var desktopPolicies = map[project.Layer]rule{
	project.Desktop:   {"L06", windowLibrary, desktopImports},
	project.View:      {"L06", windowLibrary, desktopImports},
	project.Library:   {"L06", windowLibrary, desktopImports},
	project.Recording: {"L06", windowLibrary, desktopImports},
	project.Editor:    {"L06", windowLibrary, desktopImports},
	project.Timeline:  {"L06", uiLibrary, desktopImports},
	project.Playback:  {"L06", audioLibrary + " " + uiLibrary, desktopImports},
}

var adapterPolicies = map[project.Layer]rule{
	project.Locales: {"L13", i18nLibrary, "fmt"},
	project.AV:      {"L08", "", "context os/exec syscall time"},
	project.Capture: {"L08", "github.com/ebitengine/purego", fileImports + " bufio os/exec syscall encoding/csv"},
	project.Media:   {"L08", "", fileImports + imageImports + " os/exec bufio encoding/binary"},
	project.Handoff: {
		"L08", "", fileImports + imageImports + " image/draw encoding/base64 encoding/json/jsontext bufio regexp",
	},
	project.Storage: {"L08", "", fileImports},
}

func permitted(layer project.Layer, source, target string, test bool) bool {
	if sub, ok := strings.CutPrefix(target, modulePrefix+"internal/"); ok {
		dir := "internal/" + sub
		if source == dir {
			return test
		}
		return layer.AllowsDirect(project.Layers()[dir])
	}
	if source == project.StorageAdapter && project.SQLite && slices.Contains(
		[]string{"database/sql", "modernc.org/sqlite", "net/url"}, target,
	) {
		return true
	}
	p := policy(layer)
	if strings.Contains(strings.SplitN(target, "/", 2)[0], ".") || strings.HasPrefix(target, modulePrefix) {
		return containsPath(p.external, target)
	}
	return containsPath(p.standard, target) || test && p.testPackage(target)
}

func containsPath(names, target string) bool {
	return slices.Contains(strings.Fields(names), target)
}

func (l rule) testPackage(target string) bool {
	return containsPath(testImports, target) || (l.code == "L05" || l.code == "L09") && target == "net/http/httptest"
}

func (l rule) violation(target string) string {
	switch {
	case target == mygoPlugin || strings.HasPrefix(target, mygoPlugin+"/"):
		return "L12"
	case l.code == "L02" && !strings.HasPrefix(target, modulePrefix):
		return "L01"
	case l.code == "L04" && (project.Layers()[strings.TrimPrefix(target, modulePrefix)] == project.Storage ||
		inPackages(target, "database/sql", "modernc.org/sqlite")):
		return "L03"
	default:
		return l.code
	}
}

func checkIndependentImports(name string, set *token.FileSet, file *ast.File, report *log.Logger) bool {
	valid := true
	for _, spec := range file.Imports {
		target, err := strconv.Unquote(spec.Path.Value)
		if inPackage(target, mygoPlugin) && name != "tests/e2e/testdata/automation.go" {
			report.Printf("%s: architecture L12: %s cannot import %q",
				set.PositionFor(spec.Pos(), false), path.Dir(name), target)
			valid = false
		}
		if err != nil || inPackages(target, "database/sql", "modernc.org/sqlite") {
			report.Printf("%s: architecture L08: %s cannot import %q",
				set.PositionFor(spec.Pos(), false), path.Dir(name), target)
			valid = false
		}
	}
	return valid
}

func checkArchitecture(name string, set *token.FileSet, file *ast.File, report *log.Logger) bool {
	if !strings.HasPrefix(name, "internal/") && !strings.HasPrefix(name, "cmd/") {
		return checkIndependentImports(name, set, file, report)
	}
	dir := path.Dir(name)
	layer, ok := project.Layers()[dir]
	if !ok {
		report.Printf("%s: architecture L11: unclassified package %s", name, dir)
		return false
	}
	test := strings.HasSuffix(name, "_test.go")
	valid := true
	for _, spec := range file.Imports {
		if name == catalogFile && spec.Name == nil && spec.Path.Value == `"embed"` {
			continue
		}
		target, err := strconv.Unquote(spec.Path.Value)
		if err != nil || !permitted(layer, dir, target, test) {
			report.Printf("%s: architecture %s: %s cannot import %q", set.PositionFor(spec.Pos(), false),
				policy(layer).violation(target), strings.TrimPrefix(dir, "internal/"), target)
			valid = false
		}
	}
	return valid
}
