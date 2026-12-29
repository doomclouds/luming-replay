package project

const (
	Module       = "github.com/doomclouds/luming-replay"
	App          = "luming-replay"
	FullStack    = false
	SQLite       = false
	DesktopEntry = "cmd/app"
	ServerEntry  = "cmd/server"
	E2E          = "tests/e2e"
	FuzzPackage  = "internal/domain"
	FuzzTarget   = "FuzzClip"
)

func Targets() []string {
	return []string{"windows/amd64", "linux/amd64", "darwin/arm64", "darwin/amd64"}
}

func Entries() []string {
	if serviceEnabled() {
		return []string{DesktopEntry, ServerEntry}
	}
	return []string{DesktopEntry}
}

func serviceEnabled() bool { return FullStack }

func Programs() []string {
	names := []string{App}
	if serviceEnabled() {
		names = append(names, App+"-server")
	}
	return names
}
