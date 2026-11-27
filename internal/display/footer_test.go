//go:build unix

package display_test

import (
	"strings"
	"testing"
)

func TestFooterAtBottom(t *testing.T) {
	const rows = 8
	c := startConsole(t, consoleConfig{prompt: "PROMPT> ", footer: true, cols: 24, rows: rows, prefill: rows - 1})
	c.waitForScreen("PROMPT>")
	c.send("abc")
	screen := c.waitForScreen("FOOTER:abc")
	if rowIndex(screen, "FOOTER:abc") != rows-1 || rowIndex(screen, "PROMPT> abc") != rows-2 {
		t.Fatalf("footer or input is not in its row:\n%s", screen)
	}
	c.send("\x02") // one column left
	c.waitForScreen("FOOTER:ab ")
	c.send("X\r")
	if screen := c.waitForScreen("[LINE:abXc]"); strings.Contains(screen, "FOOTER:") {
		t.Fatalf("footer remained in the transcript:\n%s", screen)
	}
}
