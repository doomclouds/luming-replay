package editor

import (
	"context"
	"strings"
	"time"

	"github.com/doomclouds/luming-replay/internal/desktop/editor/timeline"
	"github.com/doomclouds/luming-replay/internal/desktop/view"
	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/locales"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (s *Page) handoff(c *ui.Context) {
	e := &s.edit
	ui.Scroll(c.Key("handoff")).FillWidth().MinHeight(0).Grow(1).Gap(13).Children(func() {
		view.Heading(c, s.T(locales.Handoff))
		view.Caption(c, s.T(locales.PackageHint))
		view.Section(c, s.T(locales.Question))
		input := view.Field(c.Key("question"), s.T(locales.Question), s.T(locales.QuestionHint), &e.question).
			FillWidth().Shrink(0)
		input.OnChange(func() {
			e.feedback = domain.Package{}
			if strings.TrimSpace(e.question) == "" {
				e.attached = domain.Mark{}
			}
		})
		at := s.questionTime()
		s.questionContext(c, at)
		view.Action(c, s.T(locales.CreatePackage), nil, view.Primary, s.bundle).
			Disabled(strings.TrimSpace(e.question) == "" || !s.canMark()).FillWidth()
		if e.feedback.Dir != "" {
			ui.Box(c).FillWidth().Height(1).Background(view.Edge)
			view.Label(c, s.T(locales.PackageReady), 15, view.Mint).FontWeight(620)
			view.Caption(c, s.T(locales.PackageDescription))
			view.Action(c, s.T(locales.CopyPrompt), view.CopyIcon, view.Normal,
				func() { s.copyText(e.feedback.Prompt) }).FillWidth()
			view.Action(c, s.T(locales.ShowFolder), view.FolderIcon, view.Normal,
				func() { s.openFolder(e.feedback.Dir) }).FillWidth()
			view.Action(c, s.T(locales.CopyPath), nil, view.Quiet, func() { s.copyText(e.feedback.Dir) }).FillWidth()
		}
	})
}

func (s *Page) openFolder(dir string) {
	if err := mygo.Shell.OpenPath(dir); err != nil {
		s.Problem(err)
	}
}

func (s *Page) copyText(value string) {
	mygo.Clipboard.WriteText(value)
	if mygo.Clipboard.ReadText() != value {
		s.Message(locales.CopyFailed)
		return
	}
	s.Message(locales.Copied)
}

func (s *Page) bundle() {
	if !s.canMark() {
		return
	}
	s.player.Pause()
	clip := s.edit.clip.Clone()
	at := s.questionTime()
	if at < clip.In || at >= clip.Out {
		s.Message(locales.Outside)
		return
	}
	feedback := domain.Feedback{Message: s.edit.question, Locale: s.Locale()}
	s.Job(func(ctx context.Context) (func(), error) {
		ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
		defer cancel()
		result, err := s.work.Share(ctx, clip, at, feedback)
		if err != nil {
			return nil, err
		}
		return func() { s.edit.feedback = result }, nil
	})
}

func (s *Page) questionTime() time.Duration {
	if s.edit.attached.ID != "" {
		return s.edit.attached.At
	}
	return s.player.Snapshot().Presented
}

func (s *Page) questionContext(c *ui.Context, at time.Duration) {
	text := timeline.Timecode(at, s.edit.clip.FPS)
	if s.edit.attached.ID == "" {
		view.Label(c, s.T(locales.Playhead)+"   "+text, 13, view.Silver)
		return
	}
	ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
		view.Action(c, s.T(locales.Linked)+"   "+text, view.FlagIcon, view.Normal, func() { s.seek(at) }).Grow(1)
		view.Tool(c, s.T(locales.Unlink), view.CloseIcon, func() {
			source := s.edit.attached
			linked := locales.In(s.Locale()).PinPrompt(source.Text, coordinates(source))
			if source.Pinned && s.edit.question == linked {
				s.edit.question = source.Text
			}
			s.edit.attached = domain.Mark{}
			s.edit.feedback = domain.Package{}
		})
	})
}
