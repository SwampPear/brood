package ansi_test

import (
	. "github.com/SwampPear/brood/backend/internal/utils/ansi"

	"testing"
)

func TestATerminalsOwnReportsAreToldFromKeys(t *testing.T) {
	cases := map[string]bool{
		"\x1b[I":                           true,
		"\x1b[O":                           true,
		"\x1b[<35;12;4M":                   true,
		"\x1b[12;40R":                      true,
		"\x1b[?62;22c":                     true,
		"\x1b[?1007;2$y":                   true,
		"\x1b[?0u":                         true,
		"\x1b]11;rgb:ffff/ffff/ffff\x1b\\": true,
		"\x1b[I\x1b[12;40R":                true,
		"a":                                false,
		"\r":                               false,
		"\x1b[A":                           false,
		"\x1b[15~":                         false,
		"\x1b[I hello":                     false,
	}
	for data, want := range cases {
		if got := IsTerminalReport(data); got != want {
			t.Errorf("%q: got %v, want %v", data, got, want)
		}
	}
}
