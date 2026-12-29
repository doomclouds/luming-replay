package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	log.SetFlags(0)
	if err := execute(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func execute(args []string) error {
	if len(args) == 2 && args[0] == "audit" {
		return audit(args[1])
	}
	if len(args) == 3 && args[0] == "inspect" {
		return inspect(args[1], args[2])
	}
	if len(args) != 3 {
		return errors.New("expected guard action, project root and tool root")
	}
	return checkEnvironment(args[0], args[1], args[2])
}

func checkEnvironment(action, path, tools string) error {
	switch action {
	case "doctor":
	case "lint", "build", "verify":
		if err := audit(path); err != nil {
			return err
		}
	default:
		return errors.New("unknown guard action")
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return err
	}
	err = errors.Join(verifyTools(tools, action == "verify" || action == "doctor", root), root.Close())
	if err == nil {
		log.Print("Approved tool checksums verified")
	}
	return err
}

func moduleName(data []byte) string {
	for line := range strings.Lines(string(data)) {
		if strings.HasPrefix(line, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "module "))
		}
	}
	return ""
}

func audit(dir string) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	data, err := root.ReadFile("go.mod")
	if err = errors.Join(err, root.Close()); err != nil {
		return err
	}
	mod := moduleName(data)
	if mod == "" {
		return errors.New("module name missing")
	}
	key := fmt.Sprintf("%x", sha256.Sum256([]byte(mod)))[:24]
	return checkPolicy(dir, filepath.Join(os.Getenv("MYGO_POLICY_DIR"), key+".sha256"))
}

func inspect(dir, expected string) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	return errors.Join(verifyPolicy(root.FS(), expected), root.Close())
}
