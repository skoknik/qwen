// Package minicurses — 1-to-1 аналог yt_dlp/minicurses.py:
// ANSI/VT100 управляющие последовательности и многострочный вывод прогресса в терминале.
package minicurses

import (
	"fmt"
	"io"
	"strings"
)

const (
	Reset     = "\x1b[0m"
	Bold      = "\x1b[1m"
	Red       = "\x1b[31m"
	Green     = "\x1b[32m"
	Yellow    = "\x1b[33m"
	Blue      = "\x1b[34m"
	Cyan      = "\x1b[36m"
	ClearLine = "\x1b[2K\r"
)

// FormatText оборачивает текст ANSI-цветом (аналог format_text из minicurses.py).
func FormatText(text, style string, enableColor bool) string {
	if !enableColor || style == "" {
		return text
	}
	return style + text + Reset
}

// MultilinePrinter обновляет несколько строк прогресса на месте с помощью ANSI-курсора.
type MultilinePrinter struct {
	Out         io.Writer
	Lines       []string
	EnableANSI  bool
	printedRows int
}

// NewMultilinePrinter создаёт многострочный принтер с заданным числом строк.
func NewMultilinePrinter(out io.Writer, count int, enableANSI bool) *MultilinePrinter {
	return &MultilinePrinter{
		Out:        out,
		Lines:      make([]string, count),
		EnableANSI: enableANSI,
	}
}

// PrintAt обновляет строку с индексом idx и перерисовывает блок.
func (m *MultilinePrinter) PrintAt(idx int, text string) {
	if idx < 0 || idx >= len(m.Lines) {
		return
	}
	m.Lines[idx] = text
	m.Render()
}

// Render выводит актуальное состояние всех строк.
func (m *MultilinePrinter) Render() {
	if m.Out == nil {
		return
	}
	if !m.EnableANSI {
		fmt.Fprintln(m.Out, strings.Join(m.Lines, " | "))
		return
	}
	var sb strings.Builder
	if m.printedRows > 0 {
		fmt.Fprintf(&sb, "\x1b[%dA", m.printedRows)
	}
	for _, line := range m.Lines {
		sb.WriteString(ClearLine)
		sb.WriteString(line)
		sb.WriteByte('\n')
	}
	m.printedRows = len(m.Lines)
	_, _ = io.WriteString(m.Out, sb.String())
}

// End завершает многострочный вывод.
func (m *MultilinePrinter) End() {
	m.printedRows = 0
}
