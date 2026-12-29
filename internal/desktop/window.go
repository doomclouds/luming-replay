package desktop

import (
	"github.com/doomclouds/luming-replay/internal/application"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func RequestSingleInstance(name string) bool {
	defer mygo.App.SetName(mygo.App.Name())
	mygo.App.SetName(name)
	return mygo.App.RequestSingleInstanceLock()
}

func Run(workspace *application.Workspace) error {
	mygo.App.SetName("Luming Replay")
	mygo.App.SetLanguages("en", "zh-Hans")
	mygo.App.WhenReady(func() {
		mygo.Theme.SetSource(mygo.ThemeDark)
		s := New(workspace)
		s.window = mygo.NewWindow(mygo.WindowOptions{
			Title: "Luming Replay", Width: 1080, Height: 726, MinWidth: 840, MinHeight: 600,
			BackgroundColor: "#15161a", TitleBarStyle: mygo.TitleBarHidden, TitleBarHeight: 48,
			Content: ui.View(s.View),
		})
		s.listen()
	})
	return mygo.App.Run()
}

func (s *Screen) listen() {
	off := mygo.App.OnSecondInstance(func([]string, string) { s.show() })
	s.window.OnClose(func(e *mygo.CloseEvent) {
		if !s.canLeave() {
			e.PreventDefault()
		}
	})
	s.window.OnClosed(func() { off(); s.Close() })
}

func (s *Screen) show() {
	if s.window == nil || s.window.IsDestroyed() {
		return
	}
	if s.window.IsMinimized() {
		s.window.Restore()
	}
	s.window.Show()
}

func (s *Screen) canLeave() bool {
	if s.page == recordPage {
		s.message(msgStopFirst)
		s.window.Invalidate()
		return false
	}
	if s.busy {
		s.message(msgBusyClose)
		s.window.Invalidate()
		return false
	}
	if !s.unsaved() {
		return true
	}
	if s.window == nil {
		return false
	}
	answer, err := mygo.Dialog.Message(mygo.MessageOptions{
		Parent: s.window, Type: mygo.MessageWarning, Title: "Luming Replay",
		Message: s.t(msgUnsaved), Detail: s.t(msgUnsavedHint),
		Buttons: []string{s.t(msgStay), s.t(msgDiscard)}, CancelButton: 0, DefaultButton: 0,
	})
	if err != nil {
		s.problem(err)
		return false
	}
	return answer.Button == 1
}
