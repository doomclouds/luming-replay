package handoff

import (
	"bytes"
	"crypto/sha256"
	"encoding/json/v2"
	"errors"
	"fmt"
	"image/jpeg"
	"io"
	"os"
	"path/filepath"
)

var errBundle = errors.New("invalid Luming Replay feedback package")

type snapshot struct {
	evidence evidence
	summary  string
	images   [][]byte
}

func readPackage(dir string) (snapshot, error) {
	if !filepath.IsAbs(dir) {
		return snapshot{}, errBundle
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return snapshot{}, err
	}
	data, readErr := loadPackage(root)
	return data, errors.Join(readErr, root.Close())
}

func loadPackage(root *os.Root) (snapshot, error) {
	manifest, err := readFile(root, "evidence.json", maxText)
	if err != nil {
		return snapshot{}, err
	}
	var e evidence
	if err = json.Unmarshal(manifest, &e, json.RejectUnknownMembers(true)); err != nil {
		return snapshot{}, errors.Join(errBundle, err)
	}
	if !e.valid() {
		return snapshot{}, errBundle
	}
	question, err := readFile(root, "question.txt", maxText)
	if err != nil {
		return snapshot{}, err
	}
	summary := string(question)
	if summary != e.summary() {
		return snapshot{}, errBundle
	}
	data := snapshot{evidence: e, summary: summary}
	for index, frame := range e.Frames {
		img, err := readFile(root, frameName(index+1), maxImage)
		if err != nil {
			return snapshot{}, err
		}
		if !verified(img, frame) {
			return snapshot{}, errBundle
		}
		data.images = append(data.images, img)
	}
	return data, nil
}

func verified(data []byte, frame shot) bool {
	if fmt.Sprintf("%x", sha256.Sum256(data)) != frame.SHA256 {
		return false
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width > maxWidth || cfg.Height > maxHeight {
		return false
	}
	_, err = jpeg.Decode(bytes.NewReader(data))
	return err == nil
}

func readFile(root *os.Root, name string, limit int64) ([]byte, error) {
	info, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, errBundle
	}
	file, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	data, readErr := io.ReadAll(io.LimitReader(file, limit+1))
	if err := errors.Join(readErr, file.Close()); err != nil {
		return nil, err
	}
	if int64(len(data)) != info.Size() {
		return nil, errBundle
	}
	return data, nil
}
