package main

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"runtime"

	"github.com/doomclouds/luming-replay/internal/application"
	"github.com/doomclouds/luming-replay/internal/desktop"
	"github.com/doomclouds/luming-replay/internal/infrastructure/capture"
	"github.com/doomclouds/luming-replay/internal/infrastructure/handoff"
	"github.com/doomclouds/luming-replay/internal/infrastructure/media"
	"github.com/doomclouds/luming-replay/internal/infrastructure/storage"

	_ "github.com/egoist/mygo/locales/zh-Hans"
)

const appID = "org.luming.replay"

func launch() (err error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	profile := filepath.Join(dir, appID)
	lock, err := acquireProfile(profile)
	if err != nil || lock == nil {
		return err
	}
	defer func() { err = errors.Join(err, lock.Close()) }()
	store, err := storage.Open(profile)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, store.Close()) }()
	library, loadErr := application.New(store)
	if loadErr != nil {
		log.Print(loadErr)
	}
	engine := media.New()
	windows := runtime.GOOS == "windows"
	return desktop.Run(&application.Workspace{
		Capabilities: application.Capabilities{Window: windows, Clicks: windows, QuickSync: windows,
			MissingTools: !media.ToolsAvailable()},
		Library:  library,
		Recorder: capture.New(),
		Files:    storage.Files{Base: profile},
		Media:    engine,
		Bridge:   handoff.New(filepath.Join(profile, "handoff"), engine),
	})
}
