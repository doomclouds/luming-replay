package desktop

type phrase int

const (
	msgRecording phrase = iota
	msgLibrary
	msgOpenLibrary
	msgLanguage
	msgSystem
	msgPrivacy
	msgRecordTitle
	msgImportVideo
	msgRecordDisplay
	msgRecordWindow
	msgRecordRegion
	msgEntire
	msgWindow
	msgRegion
	msgDisplayHint
	msgWindowHint
	msgRegionHint
	msgRecent
	msgViewAll
	msgEmpty
	msgEmptyHint
	msgBroken
	msgBack
	msgHome
	msgClose
	msgCancel
	msgSave
	msgEdit
	msgRemove
	msgOpen
	msgNoResults
	msgDropHint
	msgVideoPath
	msgChooseFile
	msgImport
	msgSelectSource
	msgSearchWindow
	msgSearchClips
	msgRefresh
	msgScreen
	msgWindowPick
	msgAreaPick
	msgAdvanced
	msgMode
	msgFull
	msgRolling
	msgRollInfo
	msgLiveInfo
	msgFps
	msgSound
	msgNoSound
	msgChooseSound
	msgNoInput
	msgOverlays
	msgZoomClicks
	msgZoomInfo
	msgEncoder
	msgCPU
	msgHardware
	msgStart
	msgPreparing
	msgLive
	msgPaused
	msgPauseCapture
	msgResume
	msgStop
	msgFlag
	msgFinishing
	msgAdded
	msgNoHotkey
	msgRetry
	msgLoading
	msgSaveChanges
	msgSaved
	msgChanges
	msgEdits
	msgMarks
	msgTitle
	msgBackground
	msgOriginal
	msgDusk
	msgLagoon
	msgGraphite
	msgPadding
	msgMute
	msgAutoZoom
	msgFocusInfo
	msgFocus
	msgClick
	msgMark
	msgNewMark
	msgMarkHint
	msgSaveMark
	msgNoMarks
	msgCompare
	msgEndCompare
	msgPickCompare
	msgCompareInfo
	msgOnlyOne
	msgReveal
	msgForget
	msgForgetHint
	msgConfirmForget
	msgUndo
	msgRedo
	msgResetTrim
	msgExport
	msgExportTitle
	msgResolution
	msgFormat
	msgVideoQuality
	msgHigh
	msgSmall
	msgPath
	msgExportHint
	msgStartExport
	msgExporting
	msgExportSuccess
	msgEditor
	msgHandoff
	msgQuestion
	msgQuestionHint
	msgCreatePackage
	msgPackageHint
	msgPackageReady
	msgPackageDescription
	msgCopyPrompt
	msgCopyPath
	msgCopied
	msgCopyFailed
	msgError
	msgInvalidVideo
	msgInvalidTitle
	msgInvalidMark
	msgInvalidTrim
	msgLimitFocus
	msgInvalidSource
	msgMissingTools
	msgBusyClose
	msgUnsaved
	msgUnsavedHint
	msgDiscard
	msgStay
	msgDraft
	msgSelection
	msgShortcut
	msgDetail
	msgCancelled
	msgPathRequired
	msgInputRequired
	msgNoWindows
	msgNewCapture
	msgPreviewFail
	msgFrameRate
	msgStopFirst
	msgSettings
	msgSaveInfo
	msgPlayRange
	msgShowFolder
	msgPlayhead
	msgSwitchLanguage
	msgSource
	msgOpenFile
	msgPreview
	msgTarget
	msgFullSize
	msgDisable
	msgCompression
	msgChangesSaved
	msgSourceChanged
	msgThumbs
	messageCount
)

type translation struct{ zh, en string }

var words = [messageCount]translation{
	msgThumbs:        {"时间轴缩略图加载失败", "Timeline thumbnails unavailable"},
	msgSourceChanged: {"原视频已变更，请重新导入并核对内容。", "Source changed. Import again to review its contents."},
	msgRecording:     {"录制", "Record"},
	msgLibrary:       {"资料库", "Library"},
	msgOpenLibrary:   {"全部录制", "All recordings"},
	msgLanguage:      {"界面语言", "Language"},
	msgSystem:        {"跟随系统", "System"},
	msgPrivacy:       {"仅保存在本机", "Saved locally"},
	msgRecordTitle:   {"录制什么？", "What would you like to record?"},
	msgImportVideo:   {"导入视频", "Import video"},
	msgRecordDisplay: {"录制屏幕", "Record screen"},
	msgRecordWindow:  {"录制窗口", "Record window"},
	msgRecordRegion:  {"录制区域", "Record area"},
	msgEntire:        {"整个屏幕", "Entire screen"},
	msgWindow:        {"应用窗口", "One window"},
	msgRegion:        {"自选区域", "Custom area"},
	msgDisplayHint:   {"捕捉显示器上的所有操作", "Everything on a display"},
	msgWindowHint:    {"只看一个窗口，不受遮挡", "Only the app you choose"},
	msgRegionHint:    {"框选画面中的一部分", "Frame just what matters"},
	msgRecent:        {"最近录制", "Recent recordings"},
	msgViewAll:       {"查看全部", "View all"},
	msgEmpty:         {"还没有录制", "No recordings yet"},
	msgEmptyHint:     {"录制或导入一段视频，就能在这里接着编辑。", "Record or import a video to start editing."},
	msgBroken:        {"无法读取资料库，原文件已保留", "Library unavailable. Your original file is intact."},
	msgBack:          {"返回", "Back"},
	msgHome:          {"返回主页", "Home"},
	msgClose:         {"关闭", "Close"},
	msgCancel:        {"取消", "Cancel"},
	msgSave:          {"保存", "Save"},
	msgEdit:          {"编辑", "Edit"},
	msgRemove:        {"删除", "Delete"},
	msgOpen:          {"打开", "Open"},
	msgNoResults:     {"没有匹配的结果", "No matches"},
	msgDropHint:      {"支持 MP4、MOV、MKV 和 WebM", "MP4, MOV, MKV and WebM"},
	msgVideoPath:     {"本地视频路径", "Local video path"},
	msgChooseFile:    {"浏览", "Browse"},
	msgImport:        {"导入", "Import"},
	msgSelectSource:  {"选择录制来源", "Choose a source"},
	msgSearchWindow:  {"搜索窗口", "Search windows"},
	msgSearchClips:   {"搜索录制", "Search recordings"},
	msgRefresh:       {"刷新", "Refresh"},
	msgScreen:        {"屏幕", "Screen"},
	msgWindowPick:    {"选择要录制的窗口", "Select a window to record"},
	msgAreaPick:      {"拖动框选录制区域", "Drag to frame the area"},
	msgAdvanced:      {"录制设置", "Recording settings"},
	msgMode:          {"录制方式", "Recording mode"},
	msgFull:          {"完整录制", "Full recording"},
	msgRolling:       {"回溯 30 秒", "Last 30 seconds"},
	msgRollInfo:      {"停止时只保存最近 30 秒。", "Only the final 30 seconds will be saved."},
	msgLiveInfo:      {"停止后进入剪辑，原片保留在本机。", "Recording opens in the editor when stopped."},
	msgFps:           {"帧率", "Frame rate"},
	msgSound:         {"音频输入", "Audio input"},
	msgNoSound:       {"关闭", "Off"},
	msgChooseSound:   {"选择麦克风", "Select microphone"},
	msgNoInput:       {"未发现音频输入设备", "No audio inputs found"},
	msgOverlays:      {"显示鼠标", "Show cursor"},
	msgZoomClicks:    {"点击时自动聚焦", "Zoom on click"},
	msgZoomInfo:      {"记录点击位置，可在编辑时关闭缩放。", "Save click positions. Zoom can be disabled later."},
	msgEncoder:       {"视频编码", "Video encoder"},
	msgCPU:           {"兼容模式", "Software"},
	msgHardware:      {"Intel 硬件加速", "Intel Quick Sync"},
	msgStart:         {"开始录制", "Start recording"},
	msgPreparing:     {"准备录制", "Getting ready"},
	msgLive:          {"录制中", "Recording"},
	msgPaused:        {"已暂停", "Paused"},
	msgPauseCapture:  {"暂停录制", "Pause recording"},
	msgResume:        {"继续录制", "Resume recording"},
	msgStop:          {"停止录制", "Stop recording"},
	msgFlag:          {"添加标记", "Add marker"},
	msgFinishing:     {"正在保存录制", "Saving recording"},
	msgAdded:         {"已标记", "Marker added"},
	msgNoHotkey:      {"快捷键被占用，请用停止按钮", "Shortcut in use. Use the stop button."},
	msgRetry:         {"重试", "Try again"},
	msgLoading:       {"正在载入", "Loading"},
	msgSaveChanges:   {"保存更改", "Save changes"},
	msgSaved:         {"已保存", "Saved"},
	msgChanges:       {"未保存", "Unsaved"},
	msgEdits:         {"画面", "Canvas"},
	msgMarks:         {"标注", "Markers"},
	msgTitle:         {"录制名称", "Recording name"},
	msgBackground:    {"背景", "Background"},
	msgOriginal:      {"原始", "Original"},
	msgDusk:          {"暮光", "Dusk"},
	msgLagoon:        {"海湾", "Lagoon"},
	msgGraphite:      {"石墨", "Graphite"},
	msgPadding:       {"边距", "Padding"},
	msgMute:          {"静音", "Mute"},
	msgAutoZoom:      {"智能缩放", "Smart zoom"},
	msgFocusInfo:     {"点击预览添加聚焦点，拖动时间轴两端裁剪。", "Click the preview to zoom. Drag the trim handles to cut."},
	msgFocus:         {"聚焦", "Focus"},
	msgClick:         {"点击", "Click"},
	msgMark:          {"标记", "Marker"},
	msgNewMark:       {"标注内容", "Marker text"},
	msgMarkHint:      {"记下这一帧的问题", "Describe this moment"},
	msgSaveMark:      {"保存标注", "Save marker"},
	msgNoMarks:       {"在时间轴上选择位置，写下第一条标注。", "Move the playhead and add your first marker."},
	msgCompare:       {"版本对比", "Compare"},
	msgEndCompare:    {"结束对比", "Exit comparison"},
	msgPickCompare:   {"选择另一段录制", "Choose a second recording"},
	msgCompareInfo: {
		"按选区起点同步播放，短片结束后停在末帧。",
		"Synced to the start of each selection. The shorter clip holds its last frame.",
	},
	msgOnlyOne:       {"再导入或录制一段视频即可对比。", "Import or record another clip to compare."},
	msgReveal:        {"在文件夹中显示", "Show in folder"},
	msgForget:        {"从资料库移除", "Remove from library"},
	msgForgetHint:    {"原视频不会被删除。", "The original video stays on disk."},
	msgConfirmForget: {"确认移除", "Remove"},
	msgUndo:          {"撤销", "Undo"},
	msgRedo:          {"重做", "Redo"},
	msgResetTrim:     {"重置裁剪", "Reset trim"},
	msgExport:        {"导出", "Export"},
	msgExportTitle:   {"导出视频", "Export video"},
	msgResolution:    {"分辨率", "Resolution"},
	msgFormat:        {"文件格式", "Format"},
	msgVideoQuality:  {"画质", "Quality"},
	msgHigh:          {"高清", "High"},
	msgSmall:         {"小文件", "Compact"},
	msgPath:          {"导出路径", "Export path"},
	msgExportHint:    {"原片保持不变，请选择新的文件名。", "Choose a new filename. Your source stays intact."},
	msgStartExport:   {"开始导出", "Start export"},
	msgExporting:     {"正在导出", "Exporting"},
	msgExportSuccess: {"导出完成", "Export complete"},
	msgEditor:        {"返回编辑器", "Back to editor"},
	msgHandoff:       {"交给 Codex", "Share with Codex"},
	msgQuestion:      {"问题描述", "Issue description"},
	msgQuestionHint:  {"哪一步和预期不同？", "What happened? What did you expect?"},
	msgCreatePackage: {"生成交接包", "Create bundle"},
	msgPackageHint: {
		"仅提取选区内最多 5 张原始画面和问题描述。请先检查画面隐私，文件留在本机。",
		"Uses up to 5 original frames within the trim. Check for private details. Files stay local.",
	},
	msgPackageReady: {"交接包已就绪", "Bundle ready"},
	msgPackageDescription: {
		"复制说明粘贴到 Codex，或使用只读 MCP 查看交接包。",
		"Paste the prompt into Codex or read this bundle over MCP.",
	},
	msgCopyPrompt:     {"复制给 Codex", "Copy for Codex"},
	msgCopyPath:       {"复制路径", "Copy path"},
	msgCopied:         {"已复制", "Copied"},
	msgCopyFailed:     {"无法访问剪贴板", "Clipboard unavailable"},
	msgError:          {"操作未完成", "Could not complete the operation"},
	msgInvalidVideo:   {"请检查视频格式与文件路径", "Check the video format and file path"},
	msgInvalidTitle:   {"名称需为 1 至 160 个字符", "Enter a name of 1–160 characters"},
	msgInvalidMark:    {"请检查标注位置和长度", "Check the marker position and length"},
	msgInvalidTrim:    {"选区至少需要一帧", "Select at least one frame"},
	msgLimitFocus:     {"最多可保留 60 个聚焦点", "Keep up to 60 focus points"},
	msgInvalidSource:  {"请重新选择录制来源", "Choose a valid source"},
	msgMissingTools:   {"找不到 FFmpeg 或 FFprobe，请检查系统路径", "Check that FFmpeg and FFprobe are on your PATH"},
	msgBusyClose:      {"请先完成或取消当前操作", "Finish or cancel the current operation first"},
	msgUnsaved:        {"还有未保存的更改", "You have unsaved changes"},
	msgUnsavedHint:    {"离开将丢失本次未保存的编辑。", "Leaving discards unsaved edits."},
	msgDiscard:        {"放弃更改", "Discard"},
	msgStay:           {"继续编辑", "Keep editing"},
	msgDraft:          {"标注还未保存", "Marker not saved"},
	msgSelection:      {"已选片段", "Selection"},
	msgShortcut:       {"快捷键", "Shortcuts"},
	msgDetail:         {"技术详情", "Details"},
	msgCancelled:      {"已取消", "Cancelled"},
	msgPathRequired:   {"请选择本地文件", "Select a local file"},
	msgInputRequired:  {"请先填写内容", "Enter a description first"},
	msgNoWindows:      {"没有可录制的窗口，请打开目标窗口后刷新。", "Open a window and refresh to select it."},
	msgNewCapture:     {"新录制", "New recording"},
	msgPreviewFail:    {"无法预览，请确认原视频仍在原位置。", "Preview unavailable. Check that the original file is still there."},
	msgFrameRate:      {"每秒 %d 帧", "%d fps"},
	msgStopFirst:      {"请先停止录制并等待保存", "Stop recording and wait for it to save"},
	msgSettings:       {"设置", "Settings"},
	msgSaveInfo:       {"调整后点击保存，保留可编辑的版本。", "Save to keep your edits. Your original stays intact."},
	msgPlayRange:      {"播放选区", "Play selection"},
	msgShowFolder:     {"打开文件夹", "Open folder"},
	msgPlayhead:       {"当前位置", "Playhead"},
	msgSwitchLanguage: {"切换界面语言", "Change language"},
	msgSource:         {"录制来源", "Source"},
	msgOpenFile:       {"打开源文件", "Open source file"},
	msgPreview:        {"预览", "Preview"},
	msgTarget:         {"录制目标", "Recording target"},
	msgFullSize:       {"原始尺寸", "Original size"},
	msgDisable:        {"关闭", "Off"},
	msgCompression:    {"视频压缩", "Compression"},
	msgChangesSaved:   {"更改已保存", "Edits saved"},
}

func (s *Screen) t(key phrase) string {
	if s.english {
		return words[key].en
	}
	return words[key].zh
}
