package main

import "testing"

func TestRejectUnknownArguments(t *testing.T) {
	if err := run([]string{"--unknown"}); err == nil {
		t.Fatal("unexpected argument accepted")
	}
}
