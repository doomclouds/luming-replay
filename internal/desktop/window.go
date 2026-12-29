package desktop

import (
	"github.com/doomclouds/luming-replay/internal/application"
	"github.com/doomclouds/luming-replay/internal/locales"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func RequestSingleInstance(name string) bool {
	defer mygo.App.SetName(mygo.App.Name())
	mygo.App.SetName(name)
	return mygo.App.RequestSingleInstanceLock()
}

func Run(workspace *application.Workspace) error {
	if err := locales.Check(); err != nil {
		return err
	}
	mygo.App.SetName("Luming Replay")
	mygo.App.SetLanguages(locales.Languages()...)
	mygo.App.WhenReady(func() {
		mygo.Theme.SetSource(mygo.ThemeDark)
		s := New(workspace)
		w := mygo.NewWindow(mygo.WindowOptions{
			Title: "Luming Replay", Width: 1080, Height: 726, MinWidth: 840, MinHeight: 600,
			BackgroundColor: "#15161a", TitleBarStyle: mygo.TitleBarHidden, TitleBarHeight: 48,
			Content: ui.View(s.View),
		})
		s.Attach(w)
		s.listen()
	})
	return mygo.App.Run()
}

func (s *Screen) listen() {
	off := mygo.App.OnSecondInstance(func([]string, string) { s.Show() })
	s.Window().OnClose(func(e *mygo.CloseEvent) {
		if !s.canLeave() {
			e.PreventDefault()
		}
	})
	s.Window().OnClosed(func() { off(); s.Close() })
}

func (s *Screen) canLeave() bool {
	if s.recording.Running() {
		s.Message(locales.StopFirst)
		s.Window().Invalidate()
		return false
	}
	if s.Busy() {
		s.Message(locales.BusyClose)
		s.Window().Invalidate()
		return false
	}
	if s.page != editPage || !s.editor.Unsaved() {
		return true
	}
	if s.Window() == nil {
		return false
	}
	answer, err := mygo.Dialog.Message(mygo.MessageOptions{
		Parent: s.Window(), Type: mygo.MessageWarning, Title: "Luming Replay",
		Message: s.T(locales.Unsaved), Detail: s.T(locales.UnsavedHint),
		Buttons: []string{s.T(locales.Stay), s.T(locales.Discard)}, CancelButton: 0, DefaultButton: 0,
	})
	if err != nil {
		s.Problem(err)
		return false
	}
	return answer.Button == 1
}
