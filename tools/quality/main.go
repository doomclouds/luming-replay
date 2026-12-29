package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/doomclouds/luming-replay/tools/internal/project"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) != 2 {
		log.Fatal("Use sh scripts/lint.sh, build.sh or verify.sh")
	}
	if err := run(os.Args[1]); err != nil {
		log.Fatal(err)
	}
}

func run(action string) error {
	switch action {
	case "tests", "e2e", "inventory":
		data, err := os.ReadFile("scripts/required-tests.json")
		if err != nil {
			return err
		}
		required, err := requiredTests(data)
		if err != nil {
			return err
		}
		if action == "inventory" {
			return checkInventory(os.Stdin, required[e2ePackage])
		}
		if action == "e2e" {
			return checkTests(os.Stdin, []string{e2ePackage}, map[string][]string{e2ePackage: required[e2ePackage]})
		}
		delete(required, e2ePackage)
		return checkTests(os.Stdin, strings.Fields(os.Getenv("MYGO_TEST_PACKAGES")), required)
	case "profile":
		return printProfile()
	default:
		return errors.New("unknown action")
	}
}

func printProfile() error {
	values := []string{strings.Join(project.Targets(), " "), strings.Join(project.Entries(), " "),
		strings.Join(project.Programs(), " "), project.E2E, project.FuzzPackage, project.FuzzTarget, project.Module}
	for _, v := range values {
		if v == "" || strings.ContainsAny(v, "\n\r\t") {
			return errors.New("invalid build profile")
		}
		if _, err := fmt.Fprintln(os.Stdout, v); err != nil {
			return err
		}
	}
	return nil
}
