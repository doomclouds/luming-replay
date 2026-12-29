package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/doomclouds/luming-replay/internal/desktop"
)

const profileLockFile = "instance.lock"

func acquireProfile(profile string) (*os.File, error) {
	if !requestSingleInstance(profile) {
		return nil, nil
	}
	return lockProfile(profile)
}

func requestSingleInstance(profile string) bool {
	id := fmt.Sprintf("%s-%x", appID, sha256.Sum256([]byte(profile)))
	return desktop.RequestSingleInstance(id)
}

func lockProfile(profile string) (*os.File, error) {
	if !filepath.IsAbs(profile) {
		return nil, errors.New("configuration path must be absolute")
	}
	if err := os.MkdirAll(profile, 0700); err != nil {
		return nil, err
	}
	file, err := openProfileLock(filepath.Join(profile, profileLockFile))
	if err != nil || file == nil {
		return nil, err
	}
	info, err := file.Stat()
	if err == nil && !info.Mode().IsRegular() {
		err = errors.New("invalid application lock file")
	}
	if err != nil {
		return nil, errors.Join(err, file.Close())
	}
	return file, nil
}
