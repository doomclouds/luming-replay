package timeline

import (
	"math"
	"testing"
)

func TestPinProjection(t *testing.T) {
	v := testModel()
	v.PinMode = true
	w := testWindow(v, 860, 580)
	rect := find(t, w, "在画面上标注")
	w.ClickAt(rect.X+rect.W/2, rect.Y+rect.H/2)
	if len(v.Clip.Marks) != 1 {
		t.Fatal("missing pin click")
	}
	m := v.Clip.Marks[0]
	if math.Abs(m.X-.5) > .01 || math.Abs(m.Y-.5) > .01 {
		t.Fatal("pin not centered")
	}
}
