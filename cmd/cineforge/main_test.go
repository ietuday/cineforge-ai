package main

import (
	"context"
	"testing"
)

func TestInvalidCommandArguments(t *testing.T) {
	for _, args := range [][]string{
		nil,
		{"unknown"},
		{"plan"},
		{"plan", "--audio", "voice.wav"},
		{"render", "unexpected"},
		{"render", "--timeline", "missing-timeline.json"},
	} {
		if err := run(context.Background(), args); err == nil {
			t.Errorf("expected an error for %v", args)
		}
	}
}
