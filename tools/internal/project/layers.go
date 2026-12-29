package project

import "slices"

type Layer uint8

const (
	DesktopBootstrap Layer = iota + 1
	ServerBootstrap
	Domain
	Application
	Desktop
	View
	Library
	Recording
	Editor
	Timeline
	Playback
	Locales
	Storage
	AV
	Capture
	Media
	Handoff
	Protocol
	API
	Transport
)

const StorageAdapter = "internal/infrastructure/storage"

func Layers() map[string]Layer {
	layers := map[string]Layer{
		DesktopEntry:                       DesktopBootstrap,
		"internal/domain":                  Domain,
		"internal/application":             Application,
		"internal/desktop":                 Desktop,
		"internal/desktop/view":            View,
		"internal/desktop/library":         Library,
		"internal/desktop/recording":       Recording,
		"internal/desktop/editor":          Editor,
		"internal/desktop/editor/timeline": Timeline,
		"internal/desktop/editor/playback": Playback,
		"internal/locales":                 Locales,
		StorageAdapter:                     Storage,
		"internal/infrastructure/av":       AV,
		"internal/infrastructure/capture":  Capture,
		"internal/infrastructure/media":    Media,
		"internal/infrastructure/handoff":  Handoff,
	}
	if FullStack {
		layers[ServerEntry] = ServerBootstrap
		layers["internal/protocol"] = Protocol
		layers["internal/server/api"] = API
		layers["internal/client/transport"] = Transport
	}
	return layers
}

func (layer Layer) Allows(target Layer) bool {
	return slices.Contains(layer.dependencies(), target)
}

func (layer Layer) AllowsDirect(target Layer) bool {
	if layer == DesktopBootstrap {
		allowed := []Layer{Desktop, Application, Domain, Storage, Transport, Capture, Media, Handoff}
		return slices.Contains(allowed, target)
	}
	if layer == Desktop {
		return target != Timeline && target != Playback && layer.Allows(target)
	}
	return layer.Allows(target)
}

func (layer Layer) IsDesktop() bool {
	_, ok := desktopDependencies[layer]
	return ok
}

var desktopDependencies = map[Layer][]Layer{
	Desktop:   {Desktop, View, Library, Recording, Editor, Timeline, Playback, Domain, Application, Locales},
	View:      {View, Domain, Locales},
	Library:   {Library, View, Application, Domain, Locales},
	Recording: {Recording, View, Application, Domain, Locales},
	Editor:    {Editor, Timeline, Playback, View, Application, Domain, Locales},
	Timeline:  {Timeline, Domain, Locales},
	Playback:  {Playback, View, Application, Domain, Locales},
}

func (layer Layer) dependencies() []Layer {
	switch layer {
	case DesktopBootstrap:
		return []Layer{Desktop, View, Library, Recording, Editor, Timeline, Playback,
			Application, Domain, Storage, Transport, Capture, Media, Handoff, AV, Locales}
	case ServerBootstrap:
		return []Layer{API, Application, Domain, Storage, Protocol}
	case Domain, Protocol, AV, Locales:
		return []Layer{layer}
	case Application, Storage:
		return []Layer{layer, Domain}
	case Handoff:
		return []Layer{Handoff, Domain, Locales}
	case Capture, Media:
		return []Layer{layer, Domain, AV}
	case Desktop, View, Library, Recording, Editor, Timeline, Playback:
		return desktopDependencies[layer]
	case API:
		return []Layer{API, Application, Protocol, Domain}
	case Transport:
		return []Layer{Transport, Protocol, Domain}
	}
	return nil
}
