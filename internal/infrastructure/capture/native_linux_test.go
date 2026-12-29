package capture

import "testing"

func TestLocalX11(t *testing.T) {
	display, err := localDisplay(":1.0", "x11", "")
	if err != nil || display != ":1" {
		t.Fatal(display, err)
	}
	for _, settings := range [][3]string{
		{":1", "wayland", ""},
		{":1", "x11", "wayland-0"},
		{"remote:1", "x11", ""},
		{"", "x11", ""},
	} {
		if _, err = localDisplay(settings[0], settings[1], settings[2]); err == nil {
			t.Fatal("unsupported display accepted", settings)
		}
	}
}
