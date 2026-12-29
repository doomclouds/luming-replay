package desktop

import (
	"context"
	"strings"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (s *Screen) handoff(c *ui.Context) {
	e := &s.edit
	ui.Scroll(c.Key("handoff")).FillWidth().MinHeight(0).Grow(1).Gap(13).Children(func() {
		heading(c, s.t(msgHandoff))
		caption(c, s.t(msgPackageHint))
		section(c, s.t(msgQuestion))
		input := field(c.Key("question"), s.t(msgQuestion), s.t(msgQuestionHint), &e.question).FillWidth().Shrink(0)
		input.OnChange(func() { e.feedback = domain.Package{} })
		at := max(e.clip.In, min(s.preview.pos, e.clip.Out))
		label(c, s.t(msgPlayhead)+"   "+studioTimecode(at, e.clip.FPS), 13, silver)
		action(c, s.t(msgCreatePackage), nil, primary, s.bundle).
			Disabled(strings.TrimSpace(e.question) == "" || s.preview.waiting || s.preview.playing).FillWidth()
		if e.feedback.Dir != "" {
			ui.Box(c).FillWidth().Height(1).Background(edge)
			label(c, s.t(msgPackageReady), 15, mint).FontWeight(620)
			caption(c, s.t(msgPackageDescription))
			action(c, s.t(msgCopyPrompt), copyIcon, normal, func() { s.copyText(e.feedback.Prompt) }).FillWidth()
			action(c, s.t(msgShowFolder), folderIcon, normal, func() { s.openFolder(e.feedback.Dir) }).FillWidth()
			action(c, s.t(msgCopyPath), nil, quiet, func() { s.copyText(e.feedback.Dir) }).FillWidth()
		}
	})
}

func (s *Screen) openFolder(dir string) {
	if err := mygo.Shell.OpenPath(dir); err != nil {
		s.problem(err)
	}
}

func (s *Screen) copyText(value string) {
	mygo.Clipboard.WriteText(value)
	if mygo.Clipboard.ReadText() != value {
		s.message(msgCopyFailed)
		return
	}
	s.message(msgCopied)
}

func (s *Screen) bundle() {
	if s.preview.waiting || s.preview.playing {
		return
	}
	s.pause()
	clip := s.edit.clip.Clone()
	at := max(clip.In, min(s.preview.pos, clip.Out))
	feedback := domain.Feedback{Message: s.edit.question, Locale: s.locale}
	s.job(func(ctx context.Context) (func(), error) {
		ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
		defer cancel()
		result, err := s.work.Share(ctx, clip, at, feedback)
		if err != nil {
			return nil, err
		}
		return func() { s.edit.feedback = result }, nil
	})
}
