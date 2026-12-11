package ansi_test

import (
	. "github.com/SwampPear/brood/backend/internal/utils/ansi"

	"testing"
)

func TestAttentionIsABellOrANotificationAndNeverATitleOrProgress(t *testing.T) {
	cases := map[string]bool{
		"plain text":                         false,
		"ding\x07":                           true,
		"\x1b]0;◐ working\x07":               false,
		"\x1b]2;title\x1b\\":                 false,
		"\x1b]9;4;3;\x07":                    false,
		"\x1b]9;9;/Users/you\x07":            false,
		"\x1b]9;12\x07":                      false,
		"\x1b]9;3 tests failed\x07":          true,
		"\x1b]9;Codex needs you\x07":         true,
		"\x1b]9;done\x1b\\":                  true,
		"\x1b]777;notify;Claude;waiting\x07": true,
		"\x1b[31mred\x1b[0m":                 false,
	}
	for data, want := range cases {
		var seen Attention
		if got := seen.Scan([]byte(data)); got != want {
			t.Errorf("%q: got %v, want %v", data, got, want)
		}
	}
}

func TestAttentionFollowsASequenceSplitAcrossReads(t *testing.T) {
	var seen Attention
	for _, piece := range []string{"\x1b", "]0;ti", "tle", "\x07"} {
		if seen.Scan([]byte(piece)) {
			t.Fatalf("a title's closing bell was taken for a ring at %q", piece)
		}
	}
	if seen.Scan([]byte("\x1b]9")) || seen.Scan([]byte(";needs you\x1b")) {
		t.Fatal("a notification was taken for one before it ended")
	}
	if !seen.Scan([]byte("\\")) {
		t.Error("a notification split across reads was missed")
	}
}
