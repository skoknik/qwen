// Package webvtt — 1-to-1 аналог yt_dlp/webvtt.py: парсер WebVTT (.vtt),
// дедупликация реплик и конвертация субтитров в SubRip (.srt).
package webvtt

import (
	"fmt"
	"regexp"
	"strings"
)

// Cue — один субтитровый блок с временным интервалом и текстом.
type Cue struct {
	Start string
	End   string
	Lines []string
}

var (
	reCueTime = regexp.MustCompile(`^((?:\d{2}:)?\d{2}:\d{2}\.\d{3})\s+-->\s+((?:\d{2}:)?\d{2}:\d{2}\.\d{3})`)
	reTags    = regexp.MustCompile(`<[^>]+>`)
)

// Parse разбирает содержимое файла WebVTT на список реплик Cue.
func Parse(vtt string) []Cue {
	vtt = strings.ReplaceAll(vtt, "\r\n", "\n")
	vtt = strings.TrimPrefix(vtt, "\ufeff")
	blocks := strings.Split(vtt, "\n\n")
	var cues []Cue
	for _, blk := range blocks {
		rawLines := strings.Split(strings.TrimSpace(blk), "\n")
		if len(rawLines) == 0 {
			continue
		}
		if strings.HasPrefix(rawLines[0], "WEBVTT") || strings.HasPrefix(rawLines[0], "NOTE") || strings.HasPrefix(rawLines[0], "STYLE") {
			continue
		}
		timeIdx := -1
		var start, end string
		for i, l := range rawLines {
			if m := reCueTime.FindStringSubmatch(strings.TrimSpace(l)); m != nil {
				timeIdx = i
				start = normalizeTime(m[1])
				end = normalizeTime(m[2])
				break
			}
		}
		if timeIdx < 0 || timeIdx+1 >= len(rawLines) {
			continue
		}
		var textLines []string
		for _, l := range rawLines[timeIdx+1:] {
			cleaned := strings.TrimSpace(reTags.ReplaceAllString(l, ""))
			if cleaned != "" {
				textLines = append(textLines, cleaned)
			}
		}
		if len(textLines) == 0 {
			continue
		}
		// Убираем дубликаты подряд идущих одинаковых субтитров (частый артефакт авто-субтитров YouTube).
		if n := len(cues); n > 0 && strings.Join(cues[n-1].Lines, "\n") == strings.Join(textLines, "\n") {
			cues[n-1].End = end
			continue
		}
		cues = append(cues, Cue{Start: start, End: end, Lines: textLines})
	}
	return cues
}

// ToSRT конвертирует WebVTT-текст в формат SubRip (.srt).
func ToSRT(vtt string) string {
	cues := Parse(vtt)
	var sb strings.Builder
	for i, c := range cues {
		fmt.Fprintf(&sb, "%d\n%s --> %s\n%s\n\n",
			i+1,
			strings.ReplaceAll(c.Start, ".", ","),
			strings.ReplaceAll(c.End, ".", ","),
			strings.Join(c.Lines, "\n"),
		)
	}
	return sb.String()
}

func normalizeTime(t string) string {
	if strings.Count(t, ":") == 1 {
		return "00:" + t
	}
	return t
}
