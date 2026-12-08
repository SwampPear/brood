package screen_test

import (
	. "github.com/SwampPear/brood/cli/internal/screen"

	"strings"
	"testing"
	"unicode/utf8"
)

func TestTheReadyScreenIsBroodWithTheSiteLinkUnderIt(t *testing.T) {
	var rows []string
	for _, line := range strings.Split(Ready("http://127.0.0.1:5001"), "\n") {
		if strings.HasPrefix(line, "  │") {
			rows = append(rows, strings.TrimSpace(strings.Trim(strings.TrimSpace(line), "│")))
		}
	}
	if strings.Join(rows, "\n") != "brood\nhttp://127.0.0.1:5001" {
		t.Errorf("got rows %q", rows)
	}
}

func TestEveryRowOfTheBoxIsTheSameWidth(t *testing.T) {
	drawn := Ready("http://127.0.0.1:5001")
	widths := map[int]bool{}
	for _, line := range strings.Split(drawn, "\n") {
		if strings.HasPrefix(line, "  ") {
			widths[utf8.RuneCountInString(line)] = true
		}
	}
	if len(widths) != 1 {
		t.Errorf("rows of widths %v in\n%s", widths, drawn)
	}
}
