package view

import "github.com/egoist/mygo/ui"

func outline(path string) *ui.SVG {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24">` +
		`<path fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" d="`
	return ui.MustParseSVG([]byte(svg + path + `"/></svg>`))
}

var (
	Logo = ui.MustParseSVG([]byte(`<svg viewBox="0 0 36 36" width="36" height="36" xmlns="http://www.w3.org/2000/svg">
    <path fill="none" stroke="#ff6847" stroke-width="4.5" stroke-linecap="round" d="M5 11 A14 14 0 1 1 4 19"/>
    <path fill="none" stroke="#ff6847" stroke-width="4" stroke-linejoin="round" stroke-linecap="round" d="M5 4v8h8"/>
    <path fill="#ff7653" d="M15 13Q15 12 16 12.5 L24 17.2Q25.5 18 24 19L16 23.6Q15 24 15 23Z"/></svg>`))
	GlobeIcon   = outline("M3 12a9 9 0 1 0 18 0a9 9 0 1 0 -18 0M3 12h18 M12 3C6 6 6 18 12 21C18 18 18 6 12 3Z")
	FolderIcon  = outline("M3 19V5Q3 4 5 4H10L13 7H20Q21 7 21 8V18Q21 20 19 20H5Q3 20 3 19ZM3 10H21")
	ImportIcon  = outline("M12 16V3M7 8l5 -5 5 5M4 14v5q0 2 2 2h12q2 0 2 -2v-5")
	ArrowIcon   = outline("M4 12H20M13 5L20 12L13 19")
	BackIcon    = outline("M20 12H4M11 5L4 12L11 19")
	CloseIcon   = outline("M5 5L19 19M5 19L19 5")
	LockIcon    = outline("M5 11H19V21H5ZM8 11V7a4 4 0 0 1 8 0V11M12 15V17")
	FilmIcon    = outline("M3 4H21V20H3ZM8 4V20M16 4V20M3 9H8M3 15H8M16 9H21M16 15H21")
	UndoIcon    = outline("M9 5L4 10L9 15 M4 10H14a6 6 0 0 1 6 6V19")
	RedoIcon    = outline("M15 5L20 10L15 15 M20 10H10a6 6 0 0 0 -6 6V19")
	CopyIcon    = outline("M9 9H21V21H9ZM5 15H3V3H15V5")
	CompareIcon = outline("M3 5H21V19H3ZM12 5V19")
	TickIcon    = outline("M4 12L9 17L20 6")
	RepeatIcon  = outline("M4 5V11H10M4 11a8 8 0 1 1 1 6")
	PauseIcon   = outline("M8 5V19M16 5V19")
	PlayIcon    = outline("M6 4L20 12L6 20Z")
	StopIcon    = outline("M5 5H19V19H5Z")
	FlagIcon    = outline("M5 21V4H19L16 9L19 14H5")
	TrashIcon   = outline("M4 6H20M9 6V3H15V6M6 6L7 21H17L18 6M10 10V17M14 10V17")
	MicIcon     = outline("M9 6a3 3 0 1 1 6 0V12a3 3 0 1 1 -6 0ZM5 11a7 7 0 0 0 14 0M12 18V21M9 21H15")
	ExportIcon  = outline("M5 10V20H19V14M11 13L20 4M12 4H20V12")
	MonitorIcon = outline("M3 4H21V17H3ZM8 21H16M12 17V21")
	PaneIcon    = outline("M3 5H21V19H3ZM3 10H21M6 7.5H7")
	AddIcon     = outline("M5 12H19M12 5V19")
	CheckIcon   = outline("M3 12a9 9 0 1 0 18 0a9 9 0 1 0 -18 0M8 12L11 15L16 9")
)
