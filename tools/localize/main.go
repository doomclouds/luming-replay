package main

import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	"os"
)

const output = "internal/locales/catalog_gen.go"

func main() {
	log.SetFlags(0)
	if len(os.Args) == 2 && os.Args[1] == "-check" {
		if err := update(".", true); err != nil {
			log.Fatal(err)
		}
		return
	}
	if len(os.Args) != 1 {
		log.Fatal("usage: go run ./tools/localize [-check]")
	}
	if err := update(".", false); err != nil {
		log.Fatal(err)
	}
}

func update(dir string, check bool) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	return errors.Join(syncCatalog(root, check), root.Close())
}

func syncCatalog(root *os.Root, check bool) error {
	input, err := root.OpenRoot("internal/locales")
	if err != nil {
		return err
	}
	all, err := load(input.FS())
	if err = errors.Join(err, input.Close()); err != nil {
		return err
	}
	data, err := generate(all)
	if err != nil {
		return err
	}
	current, err := root.ReadFile(output)
	if err != nil && (check || !errors.Is(err, os.ErrNotExist)) {
		return err
	}
	if bytes.Equal(current, data) {
		return nil
	}
	if check {
		return fmt.Errorf("%s is stale, run go run ./tools/localize", output)
	}
	return replace(root, data)
}

func replace(root *os.Root, data []byte) error {
	path := "internal/locales/.catalog-" + rand.Text()
	file, err := root.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	_, err = file.Write(data)
	if err = errors.Join(err, file.Close()); err == nil {
		err = root.Rename(path, output)
	}
	if err != nil {
		return errors.Join(err, root.Remove(path))
	}
	return nil
}
