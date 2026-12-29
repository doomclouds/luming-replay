package locales

type Key uint16

const (
	Added Key = iota
	AreaDrag
	AreaFull
	AreaHeight
	AreaHintHeight
	AreaHintWidth
	AreaHintX
	AreaHintY
	AreaInvalid
	AreaPick
	AreaRatio
	AreaWidth
	AreaX
	AreaY
	AutoZoom
	Back
	Background
	Broken
	BusyClose
	Cancel
	Cancelled
	ChangesSaved
	ChooseFile
	ChooseNew
	ChooseSound
	Cleanup
	Click
	Close
	Compare
	CompareInfo
	ConfirmForget
	Copied
	CopyFailed
	CopyPath
	CopyPrompt
	CreatePackage
	Detail
	Discard
	DisplayHint
	Draft
	DropHint
	Dusk
	Editor
	Edits
	Empty
	EmptyHint
	Encoder
	EndCompare
	Entire
	Error
	Export
	ExportHint
	ExportSuccess
	ExportTitle
	Exporting
	FileExists
	Finishing
	Flag
	Focus
	FocusInfo
	Forget
	ForgetHint
	Format
	Full
	FullSize
	Graphite
	Handoff
	HandoffFrameTool
	HandoffInvalidImage
	HandoffInvalidMessage
	HandoffInvalidRange
	HandoffInvalidSize
	HandoffQuestion
	HandoffSummaryTool
	HandoffWarning
	Hardware
	High
	Home
	Import
	ImportVideo
	InputRequired
	InvalidMark
	InvalidSource
	InvalidTitle
	InvalidTrim
	InvalidVideo
	Lagoon
	Language
	LanguageName
	Library
	LimitFocus
	Linked
	Live
	LiveInfo
	Loading
	Mark
	MarkHint
	MarkRejected
	Marks
	MissingTools
	Mode
	Mute
	NewMark
	NoAccess
	NoHotkey
	NoInput
	NoMarks
	NoResults
	NoSound
	NoWindows
	OnlyOne
	Original
	Outside
	Overlays
	PackageDescription
	PackageHint
	PackageReady
	Path
	PathRequired
	PauseCapture
	Paused
	PickCompare
	PinHint
	PinNew
	Playhead
	Preparing
	PreviewFail
	Privacy
	Question
	QuestionBusy
	QuestionHint
	Recent
	RecordDisplay
	RecordRegion
	RecordTitle
	RecordWindow
	Redo
	Refresh
	Region
	RegionHint
	ResetTrim
	Resolution
	Resume
	Retry
	Reveal
	Review
	RollInfo
	Rolling
	Save
	SaveFailed
	SaveMark
	SearchClips
	SearchWindow
	SelectSource
	Selection
	ShowFolder
	Small
	SoftwareEncoder
	Sound
	SourceChanged
	Speaker
	Start
	StartExport
	Stay
	Stop
	StopFirst
	StudioBack
	StudioEdited
	StudioEnd
	StudioFocus
	StudioMark
	StudioNext
	StudioNextMark
	StudioOriginal
	StudioPause
	StudioPin
	StudioPlay
	StudioPreviousMark
	StudioReset
	StudioSetEnd
	StudioSetStart
	StudioSpan
	StudioStart
	StudioTime
	StudioWaiting
	StudioZoomIn
	StudioZoomOut
	System
	Thumbs
	Title
	ToolsAtLaunch
	Undo
	Unlink
	Unpin
	Unsaved
	UnsavedHint
	VideoPath
	VideoQuality
	ViewAll
	WaitFrame
	Window
	WindowHint
	WindowPick
	ZoomClicks
	keyCount
)

var messageKeys = [keyCount]string{
	Added:                 "added",
	AreaDrag:              "areaDrag",
	AreaFull:              "areaFull",
	AreaHeight:            "areaHeight",
	AreaHintHeight:        "areaHintHeight",
	AreaHintWidth:         "areaHintWidth",
	AreaHintX:             "areaHintX",
	AreaHintY:             "areaHintY",
	AreaInvalid:           "areaInvalid",
	AreaPick:              "areaPick",
	AreaRatio:             "areaRatio",
	AreaWidth:             "areaWidth",
	AreaX:                 "areaX",
	AreaY:                 "areaY",
	AutoZoom:              "autoZoom",
	Back:                  "back",
	Background:            "background",
	Broken:                "broken",
	BusyClose:             "busyClose",
	Cancel:                "cancel",
	Cancelled:             "cancelled",
	ChangesSaved:          "changesSaved",
	ChooseFile:            "chooseFile",
	ChooseNew:             "chooseNew",
	ChooseSound:           "chooseSound",
	Cleanup:               "cleanup",
	Click:                 "click",
	Close:                 "close",
	Compare:               "compare",
	CompareInfo:           "compareInfo",
	ConfirmForget:         "confirmForget",
	Copied:                "copied",
	CopyFailed:            "copyFailed",
	CopyPath:              "copyPath",
	CopyPrompt:            "copyPrompt",
	CreatePackage:         "createPackage",
	Detail:                "detail",
	Discard:               "discard",
	DisplayHint:           "displayHint",
	Draft:                 "draft",
	DropHint:              "dropHint",
	Dusk:                  "dusk",
	Editor:                "editor",
	Edits:                 "edits",
	Empty:                 "empty",
	EmptyHint:             "emptyHint",
	Encoder:               "encoder",
	EndCompare:            "endCompare",
	Entire:                "entire",
	Error:                 "error",
	Export:                "export",
	ExportHint:            "exportHint",
	ExportSuccess:         "exportSuccess",
	ExportTitle:           "exportTitle",
	Exporting:             "exporting",
	FileExists:            "fileExists",
	Finishing:             "finishing",
	Flag:                  "flag",
	Focus:                 "focus",
	FocusInfo:             "focusInfo",
	Forget:                "forget",
	ForgetHint:            "forgetHint",
	Format:                "format",
	Full:                  "full",
	FullSize:              "fullSize",
	Graphite:              "graphite",
	Handoff:               "handoff",
	HandoffFrameTool:      "handoffFrameTool",
	HandoffInvalidImage:   "handoffInvalidImage",
	HandoffInvalidMessage: "handoffInvalidMessage",
	HandoffInvalidRange:   "handoffInvalidRange",
	HandoffInvalidSize:    "handoffInvalidSize",
	HandoffQuestion:       "handoffQuestion",
	HandoffSummaryTool:    "handoffSummaryTool",
	HandoffWarning:        "handoffWarning",
	Hardware:              "hardware",
	High:                  "high",
	Home:                  "home",
	Import:                "import",
	ImportVideo:           "importVideo",
	InputRequired:         "inputRequired",
	InvalidMark:           "invalidMark",
	InvalidSource:         "invalidSource",
	InvalidTitle:          "invalidTitle",
	InvalidTrim:           "invalidTrim",
	InvalidVideo:          "invalidVideo",
	Lagoon:                "lagoon",
	Language:              "language",
	LanguageName:          "languageName",
	Library:               "library",
	LimitFocus:            "limitFocus",
	Linked:                "linked",
	Live:                  "live",
	LiveInfo:              "liveInfo",
	Loading:               "loading",
	Mark:                  "mark",
	MarkHint:              "markHint",
	MarkRejected:          "markRejected",
	Marks:                 "marks",
	MissingTools:          "missingTools",
	Mode:                  "mode",
	Mute:                  "mute",
	NewMark:               "newMark",
	NoAccess:              "noAccess",
	NoHotkey:              "noHotkey",
	NoInput:               "noInput",
	NoMarks:               "noMarks",
	NoResults:             "noResults",
	NoSound:               "noSound",
	NoWindows:             "noWindows",
	OnlyOne:               "onlyOne",
	Original:              "original",
	Outside:               "outside",
	Overlays:              "overlays",
	PackageDescription:    "packageDescription",
	PackageHint:           "packageHint",
	PackageReady:          "packageReady",
	Path:                  "path",
	PathRequired:          "pathRequired",
	PauseCapture:          "pauseCapture",
	Paused:                "paused",
	PickCompare:           "pickCompare",
	PinHint:               "pinHint",
	PinNew:                "pinNew",
	Playhead:              "playhead",
	Preparing:             "preparing",
	PreviewFail:           "previewFail",
	Privacy:               "privacy",
	Question:              "question",
	QuestionBusy:          "questionBusy",
	QuestionHint:          "questionHint",
	Recent:                "recent",
	RecordDisplay:         "recordDisplay",
	RecordRegion:          "recordRegion",
	RecordTitle:           "recordTitle",
	RecordWindow:          "recordWindow",
	Redo:                  "redo",
	Refresh:               "refresh",
	Region:                "region",
	RegionHint:            "regionHint",
	ResetTrim:             "resetTrim",
	Resolution:            "resolution",
	Resume:                "resume",
	Retry:                 "retry",
	Reveal:                "reveal",
	Review:                "review",
	RollInfo:              "rollInfo",
	Rolling:               "rolling",
	Save:                  "save",
	SaveFailed:            "saveFailed",
	SaveMark:              "saveMark",
	SearchClips:           "searchClips",
	SearchWindow:          "searchWindow",
	SelectSource:          "selectSource",
	Selection:             "selection",
	ShowFolder:            "showFolder",
	Small:                 "small",
	SoftwareEncoder:       "softwareEncoder",
	Sound:                 "sound",
	SourceChanged:         "sourceChanged",
	Speaker:               "speaker",
	Start:                 "start",
	StartExport:           "startExport",
	Stay:                  "stay",
	Stop:                  "stop",
	StopFirst:             "stopFirst",
	StudioBack:            "studioBack",
	StudioEdited:          "studioEdited",
	StudioEnd:             "studioEnd",
	StudioFocus:           "studioFocus",
	StudioMark:            "studioMark",
	StudioNext:            "studioNext",
	StudioNextMark:        "studioNextMark",
	StudioOriginal:        "studioOriginal",
	StudioPause:           "studioPause",
	StudioPin:             "studioPin",
	StudioPlay:            "studioPlay",
	StudioPreviousMark:    "studioPreviousMark",
	StudioReset:           "studioReset",
	StudioSetEnd:          "studioSetEnd",
	StudioSetStart:        "studioSetStart",
	StudioSpan:            "studioSpan",
	StudioStart:           "studioStart",
	StudioTime:            "studioTime",
	StudioWaiting:         "studioWaiting",
	StudioZoomIn:          "studioZoomIn",
	StudioZoomOut:         "studioZoomOut",
	System:                "system",
	Thumbs:                "thumbs",
	Title:                 "title",
	ToolsAtLaunch:         "toolsAtLaunch",
	Undo:                  "undo",
	Unlink:                "unlink",
	Unpin:                 "unpin",
	Unsaved:               "unsaved",
	UnsavedHint:           "unsavedHint",
	VideoPath:             "videoPath",
	VideoQuality:          "videoQuality",
	ViewAll:               "viewAll",
	WaitFrame:             "waitFrame",
	Window:                "window",
	WindowHint:            "windowHint",
	WindowPick:            "windowPick",
	ZoomClicks:            "zoomClicks",
}

var templateKeys = [...]string{
	"advancedRate",
	"editNote",
	"handoffFrame",
	"handoffPrompt",
	"handoffTimes",
	"invalidDestination",
	"linkNote",
	"openClip",
	"pinPrompt",
	"recordingSummary",
	"removeNote",
}

func (m *Messages) AdvancedRate(rate string) string {
	return catalog.Format(m.tag, "advancedRate", map[string]any{
		"rate": rate,
	})
}

func (m *Messages) EditNote(title string) string {
	return catalog.Format(m.tag, "editNote", map[string]any{
		"title": title,
	})
}

func (m *Messages) HandoffFrame(index, stamp string) string {
	return catalog.Format(m.tag, "handoffFrame", map[string]any{
		"index": index,
		"stamp": stamp,
	})
}

func (m *Messages) HandoffPrompt(directory string) string {
	return catalog.Format(m.tag, "handoffPrompt", map[string]any{
		"directory": directory,
	})
}

func (m *Messages) HandoffTimes(start, end, issue string) string {
	return catalog.Format(m.tag, "handoffTimes", map[string]any{
		"start": start,
		"end":   end,
		"issue": issue,
	})
}

func (m *Messages) InvalidDestination(format string) string {
	return catalog.Format(m.tag, "invalidDestination", map[string]any{
		"format": format,
	})
}

func (m *Messages) LinkNote(title string) string {
	return catalog.Format(m.tag, "linkNote", map[string]any{
		"title": title,
	})
}

func (m *Messages) OpenClip(title string) string {
	return catalog.Format(m.tag, "openClip", map[string]any{
		"title": title,
	})
}

func (m *Messages) PinPrompt(note, position string) string {
	return catalog.Format(m.tag, "pinPrompt", map[string]any{
		"note":     note,
		"position": position,
	})
}

func (m *Messages) RecordingSummary(rate, frames string) string {
	return catalog.Format(m.tag, "recordingSummary", map[string]any{
		"rate":   rate,
		"frames": frames,
	})
}

func (m *Messages) RemoveNote(title string) string {
	return catalog.Format(m.tag, "removeNote", map[string]any{
		"title": title,
	})
}
