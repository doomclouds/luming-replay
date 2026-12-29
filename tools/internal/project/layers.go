package project

import "slices"

type Layer uint8

const (
	DesktopBootstrap Layer = iota + 1
	ServerBootstrap
	Domain
	Application
	Desktop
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
		DesktopEntry:                      DesktopBootstrap,
		"internal/domain":                 Domain,
		"internal/application":            Application,
		"internal/desktop":                Desktop,
		StorageAdapter:                    Storage,
		"internal/infrastructure/av":      AV,
		"internal/infrastructure/capture": Capture,
		"internal/infrastructure/media":   Media,
		"internal/infrastructure/handoff": Handoff,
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
	return (layer != DesktopBootstrap || target != AV) && layer.Allows(target)
}

func (layer Layer) dependencies() []Layer {
	switch layer {
	case DesktopBootstrap:
		return []Layer{Desktop, Application, Domain, Storage, Transport, Capture, Media, Handoff, AV}
	case ServerBootstrap:
		return []Layer{API, Application, Domain, Storage, Protocol}
	case Domain, Protocol, AV:
		return []Layer{layer}
	case Application, Storage, Handoff:
		return []Layer{layer, Domain}
	case Capture, Media:
		return []Layer{layer, Domain, AV}
	case Desktop:
		return []Layer{Desktop, Domain, Application}
	case API:
		return []Layer{API, Application, Protocol, Domain}
	case Transport:
		return []Layer{Transport, Protocol, Domain}
	}
	return nil
}
