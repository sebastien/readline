package display

import (
	"os"

	"github.com/reeflective/readline/internal/color"
	"github.com/reeflective/readline/internal/term"
	"github.com/rivo/uniseg"
)

// SetFooter supplies a single line of plain text for the last terminal row.
// The provider runs during redraw when the input and its helpers leave room.
// Return an empty string to hide the footer.
func (e *Engine) SetFooter(provider func(line []rune, cursor int) string) {
	e.footer = provider
}

// SetFooterStyle sets the footer's SGR parameters, such as "36" for cyan.
// An empty string uses the terminal's default text style.
func (e *Engine) SetFooterStyle(style string) {
	e.footerStyle = style
}

func (e *Engine) renderFooter() {
	if e.footer == nil || e.hintRows != 0 || e.compRows != 0 {
		return
	}
	width, height, err := term.GetSize(int(os.Stderr.Fd()))
	if err != nil || width < 2 || height <= e.lineRows+1 || e.startRows+e.lineRows >= height {
		return
	}
	text := e.footer(*e.line, e.cursor.Pos())
	if text != "" {
		text = fitFooter(text, width-1)
		if e.footerStyle != "" {
			text = color.Fmt(e.footerStyle) + text + color.Reset
		}
		e.writeFooter(height, text)
		e.footerRow = height
	}
}

// ClearFooter removes the footer before rendering that can scroll the viewport.
func (e *Engine) ClearFooter() {
	if e.footerRow == 0 {
		return
	}
	if e.footerRow == term.GetLength() {
		e.writeFooter(e.footerRow, "")
	}
	e.footerRow = 0
}

func (e *Engine) writeFooter(row int, text string) {
	term.BeginBuffer()
	defer term.EndBuffer()
	term.WriteString(term.SaveCursorPos)
	term.Printf("\x1b[%d;1H", row)
	term.WriteString(term.ClearLine)
	term.WriteString(text)
	term.WriteString(term.RestoreCursorPos)
}

func fitFooter(text string, width int) string {
	if uniseg.StringWidth(text) <= width {
		return text
	}
	used := 0
	clusters := uniseg.NewGraphemes(text)
	for clusters.Next() {
		used += clusters.Width()
		if used >= width {
			start, _ := clusters.Positions()
			return text[:start] + "…"
		}
	}
	return text
}
