package media

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/doomclouds/luming-replay/internal/domain"
)

type sourceFile struct {
	args    []string
	version domain.SourceVersion
}

func readSource(path string) (sourceFile, error) {
	absolute, err := local(path)
	if err != nil {
		return sourceFile{}, err
	}
	resolved, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return sourceFile{}, err
	}
	if _, err = local(resolved); err != nil {
		return sourceFile{}, err
	}
	version, err := signature(resolved)
	if err != nil {
		return sourceFile{}, err
	}
	args := []string{"-protocol_whitelist", "file", "-format_whitelist", containers, "-i", "file:" + resolved}
	return sourceFile{args: args, version: version}, nil
}

func signature(path string) (version domain.SourceVersion, err error) {
	info, err := os.Stat(path)
	if err != nil {
		return version, err
	}
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return version, errors.New("expected a nonempty video file")
	}
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return version, err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	file, err := root.Open(filepath.Base(path))
	if err != nil {
		return version, err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	return fileSignature(path, file, info)
}

func fileSignature(path string, file *os.File, info os.FileInfo) (domain.SourceVersion, error) {
	var version domain.SourceVersion
	opened, err := file.Stat()
	if err != nil || !sameSource(info, opened) {
		return version, errors.Join(domain.ErrSourceChanged, err)
	}
	id, err := sampleID(file, opened.Size())
	if err != nil {
		return version, err
	}
	latest, err := os.Stat(path)
	if err != nil || !sameSource(opened, latest) {
		return version, errors.Join(domain.ErrSourceChanged, err)
	}
	return domain.SourceVersion{Size: opened.Size(), ModifiedNS: opened.ModTime().UnixNano(), ID: id}, nil
}

func sameSource(a, b os.FileInfo) bool {
	return os.SameFile(a, b) && a.Size() == b.Size() && a.ModTime().Equal(b.ModTime())
}

func sampleID(file *os.File, size int64) (string, error) {
	const chunk = 4096
	var data [3 * chunk]byte
	n := int(min(size, chunk))
	last := size - int64(n)
	for i, offset := range []int64{0, last / 2, last} {
		if _, err := file.ReadAt(data[i*n:(i+1)*n], offset); err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("%x", sha256.Sum256(data[:3*n])), nil
}

func input(clip domain.Clip) ([]string, error) {
	source, err := readSource(clip.Path)
	if err != nil || source.version != clip.Version {
		return nil, errors.Join(domain.ErrSourceChanged, err)
	}
	return source.args, nil
}

func verify(clip domain.Clip, operation error) error {
	_, err := input(clip)
	return errors.Join(operation, err)
}
