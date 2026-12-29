package main

import (
	"strings"
	"testing"
)

func TestRequireExecutedTests(t *testing.T) {
	const start = `{"Action":"start","Package":"team"}` + "\n"
	const run = `{"Action":"run","Package":"team","Test":"TestTask/Case"}` + "\n"
	const pass = `{"Action":"pass","Package":"team","Test":"TestTask/Case"}` + "\n"
	const end = `{"Action":"pass","Package":"team"}` + "\n"
	const parentRun = `{"Action":"run","Package":"team","Test":"TestTask"}` + "\n"
	const parentPass = `{"Action":"pass","Package":"team","Test":"TestTask"}` + "\n"
	const passed = start + parentRun + run + pass + parentPass + end
	for _, sample := range []struct {
		stream string
		wantOK bool
	}{
		{passed, true},
		{start + run + pass + end, false},
		{"", false},
		{start + end, false},
		{start + pass + end, false},
		{start + run + end, false},
		{run + pass + end, false},
		{start + run + pass, false},
		{strings.ReplaceAll(passed, "TestTask/Case", "TestTask"), false},
		{strings.ReplaceAll(passed, "TestTask/Case", "TestTask/Case2"), false},
		{strings.ReplaceAll(passed, "team", "other"), false},
		{strings.ReplaceAll(passed, "team", "other") + strings.ReplaceAll(passed, "Case", "Other"), false},
		{passed + `{"Action":"skip","Package":"team","Test":"Other"}`, false},
		{passed + `{"Action":"fail","Package":"team"}`, false},
		{passed + `{"Action":"build-fail","ImportPath":"team"}`, false},
		{passed + "{", false},
	} {
		required := map[string][]string{"team": {"TestTask/Case"}}
		err := checkTests(strings.NewReader(sample.stream), []string{"team"}, required)
		if (err == nil) != sample.wantOK {
			t.Errorf("unexpected result for %q: %v", sample.stream, err)
		}
	}
	required := map[string][]string{"team": {"TestTask/Case"}, "removed": {"TestMissing"}}
	if err := checkTests(strings.NewReader(passed), []string{"team"}, required); err == nil {
		t.Error("accepted missing required package")
	}
	delete(required, "removed")
	if err := checkTests(strings.NewReader(passed), []string{"team", "new"}, required); err == nil {
		t.Error("accepted missing dynamically discovered package")
	}
}

func TestRequiredManifest(t *testing.T) {
	const e2e = `"` + e2ePackage + `":["TestDesktop"]`
	const team = `"` + modulePrefix + `internal/domain":["TestTask/Case","FuzzTask"]`
	if _, err := requiredTests([]byte("{" + e2e + "," + team + "}")); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []string{
		"", "{}", "null", "[]", "{" + e2e + "}", "{" + team + "}",
		"{" + e2e + "," + team + "," + team + "}",
		"{" + e2e + `,"` + modulePrefix + `internal/domain":[]}`,
		"{" + e2e + `,"` + modulePrefix + `internal/domain":[""]}`,
		"{" + e2e + `,"` + modulePrefix + `internal/domain":["TestTask","TestTask"]}`,
		"{" + e2e + `,"` + modulePrefix + `internal/domain":["TestTask/"]}`,
		"{" + e2e + `,"` + modulePrefix + `internal/domain":[1]}`,
		"{" + e2e + `,"unknown":["TestTask"]}`,
		"{" + team + `,"` + e2ePackage + `":["TestDesktop/"]}`,
	} {
		if _, err := requiredTests([]byte(invalid)); err == nil {
			t.Errorf("accepted invalid manifest %q", invalid)
		}
	}
}

func TestE2EInventory(t *testing.T) {
	names := []string{"TestDesktop", "TestOther"}
	output := "TestDesktop\r\nTestOther\r\nok  \t" + e2ePackage + "\t0.01s\r\n"
	if err := checkInventory(strings.NewReader(output), names); err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{"", "TestDesktop", "TestDesktop\nTestOtherExtra", "TestDesktop\n TestOther"} {
		if err := checkInventory(strings.NewReader(line), names); err == nil {
			t.Errorf("accepted incomplete inventory %q", line)
		}
	}
}

func TestE2ESubtest(t *testing.T) {
	const child = "TestDesktop/Case"
	if err := validateNames(e2ePackage, []string{child}); err != nil {
		t.Fatal(err)
	}
	if err := checkInventory(strings.NewReader("TestDesktop\n"), []string{child}); err != nil {
		t.Fatal(err)
	}
	if err := checkInventory(strings.NewReader("TestDesktopOther\n"), []string{child}); err == nil {
		t.Fatal("prefix accepted")
	}
}

func TestE2EExecution(t *testing.T) {
	const log = `{"Action":"start","Package":"` + e2ePackage + `"}
{"Action":"run","Package":"` + e2ePackage + `","Test":"TestDesktop"}
{"Action":"pass","Package":"` + e2ePackage + `","Test":"TestDesktop"}
{"Action":"pass","Package":"` + e2ePackage + `"}`
	required := map[string][]string{e2ePackage: {"TestDesktop"}}
	if err := checkTests(strings.NewReader(log), []string{e2ePackage}, required); err != nil {
		t.Fatal(err)
	}
	nested := map[string][]string{e2ePackage: {"TestDesktop/Case"}}
	if err := checkTests(strings.NewReader(log), []string{e2ePackage}, nested); err == nil {
		t.Fatal("missing child accepted")
	}
	child := strings.ReplaceAll(log, "TestDesktop", "TestDesktop/Case")
	if err := checkTests(strings.NewReader(child), []string{e2ePackage}, nested); err == nil {
		t.Fatal("accepted a child without its top-level run and pass")
	}
	outer, inner := strings.Split(log, "\n"), strings.Split(child, "\n")
	together := strings.Join([]string{outer[0], outer[1], inner[1], inner[2], outer[2], outer[3]}, "\n")
	if err := checkTests(strings.NewReader(together), []string{e2ePackage}, nested); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []string{
		strings.ReplaceAll(log, "tests/e2e", "tests/ui"),
		strings.ReplaceAll(log, "TestDesktop", "TestDesktop2"),
		strings.Replace(log, "pass", "skip", 1),
	} {
		if err := checkTests(strings.NewReader(invalid), []string{e2ePackage}, required); err == nil {
			t.Errorf("accepted incomplete E2E results %q", invalid)
		}
	}
}
