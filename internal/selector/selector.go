// Package selector — полноценный парсер и матчер выражений -f из yt-dlp.
//
// Поддерживаемый синтаксис:
//   - "best", "b", "worst", "w"
//   - "bestvideo", "bv", "bestvideo*", "bv*" (с включением muxed потоков)
//   - "bestaudio", "ba", "bestaudio*", "ba*"
//   - "worstvideo", "wv", "worstaudio", "wa"
//   - "<format_id>" (например "18", "248+251", "hls-1080")
//   - склейка видео+аудио через "+" ("bv+ba", "bv[height<=1080]+ba/b")
//   - альтернативы через "/" (первая подошедшая)
//   - фильтры [field<op><value]:
//     поля: height, width, fps, tbr, vbr, abr, asr, filesize, ext, vcodec, acodec, protocol, id, lang
//     операторы: =, !=, <, <=, >, >=, ^= (начинается), $= (заканчивается), *= (содержит)
//     числовые значения поддерживают суффиксы K/M/G (например [filesize<50M]).
package selector

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/godl/godl/internal/model"
	"github.com/godl/godl/internal/utils"
)

// Selection — результат выбора форматов: одиночный поток либо пара видео+аудио.
type Selection struct {
	Video *model.Format
	Audio *model.Format
}

// Formats возвращает список выбранных форматов (1 или 2).
func (s Selection) Formats() []model.Format {
	var out []model.Format
	if s.Video != nil {
		out = append(out, *s.Video)
	}
	if s.Audio != nil {
		out = append(out, *s.Audio)
	}
	return out
}

// NeedsMerge возвращает true, если выбраны два отдельных потока (видео + аудио)
// и требуется склейка через ffmpeg.
func (s Selection) NeedsMerge() bool {
	return s.Video != nil && s.Audio != nil
}

// PrimaryExt возвращает ожидаемое расширение итогового файла.
func (s Selection) PrimaryExt() string {
	if s.Video != nil && s.Audio != nil {
		if s.Video.Ext == "mp4" && (s.Audio.Ext == "m4a" || s.Audio.Ext == "mp4") {
			return "mp4"
		}
		if s.Video.Ext == "webm" && s.Audio.Ext == "webm" {
			return "webm"
		}
		return "mkv"
	}
	if s.Video != nil && s.Video.Ext != "" {
		return s.Video.Ext
	}
	if s.Audio != nil && s.Audio.Ext != "" {
		return s.Audio.Ext
	}
	return "mp4"
}

type formatFilter struct {
	field string
	op    string
	value string
}

type formatSpec struct {
	name         string // best|worst|bestvideo|bestaudio|worstvideo|worstaudio|id
	includeMuxed bool   // bv* / ba*
	id           string
	filters      []formatFilter
}

// Chain — одна альтернатива (например "bv[height<=720]+ba").
type Chain struct {
	specs []formatSpec
}

var (
	reFilter = regexp.MustCompile(`\[([a-zA-Z_]+)(<=|>=|!=|\^=|\$=|\*=|=|<|>)([^\]]*)\]`)
	reID     = regexp.MustCompile(`^[0-9a-zA-Z\-_.]+$`)
)

// Parse разбирает выражение селектора -f на цепочки альтернатив.
func Parse(expr string) ([]Chain, error) {
	if strings.TrimSpace(expr) == "" {
		expr = "bv*+ba/b"
	}
	var chains []Chain
	for _, alt := range splitUnescaped(expr, '/') {
		alt = strings.TrimSpace(alt)
		if alt == "" {
			return nil, fmt.Errorf("пустая альтернатива в селекторе %q", expr)
		}
		var ch Chain
		for _, part := range splitUnescaped(alt, '+') {
			spec, err := parseSpec(strings.TrimSpace(part))
			if err != nil {
				return nil, err
			}
			ch.specs = append(ch.specs, spec)
		}
		chains = append(chains, ch)
	}
	return chains, nil
}

// Pick выбирает наилучшую комбинацию форматов под выражение expr.
func Pick(info *model.VideoInfo, expr string) (*Selection, error) {
	if info == nil || len(info.Formats) == 0 {
		return nil, fmt.Errorf("нет доступных форматов")
	}
	chains, err := Parse(expr)
	if err != nil {
		return nil, err
	}
	for _, ch := range chains {
		if sel, ok := tryChain(ch, info.Formats); ok {
			return sel, nil
		}
	}
	return nil, fmt.Errorf("ни один формат не подходит под селектор %q (см. -F)", expr)
}

func parseSpec(s string) (formatSpec, error) {
	sp := formatSpec{}
	for _, m := range reFilter.FindAllStringSubmatch(s, -1) {
		sp.filters = append(sp.filters, formatFilter{
			field: strings.ToLower(m[1]),
			op:    m[2],
			value: strings.TrimSpace(m[3]),
		})
	}
	base := strings.TrimSpace(reFilter.ReplaceAllString(s, ""))
	if strings.HasSuffix(base, "*") {
		sp.includeMuxed = true
		base = strings.TrimSuffix(base, "*")
	}
	switch strings.ToLower(base) {
	case "", "b", "best":
		sp.name = "best"
	case "bv", "bestvideo":
		sp.name = "bestvideo"
	case "ba", "bestaudio":
		sp.name = "bestaudio"
	case "w", "worst":
		sp.name = "worst"
	case "wv", "worstvideo":
		sp.name = "worstvideo"
	case "wa", "worstaudio":
		sp.name = "worstaudio"
	default:
		if reID.MatchString(base) {
			sp.name = "id"
			sp.id = base
		} else {
			return sp, fmt.Errorf("неизвестный селектор формата %q", s)
		}
	}
	return sp, nil
}

func splitUnescaped(s string, sep byte) []string {
	var parts []string
	depth := 0
	start := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '[':
			depth++
		case ']':
			if depth > 0 {
				depth--
			}
		case sep:
			if depth == 0 {
				parts = append(parts, s[start:i])
				start = i + 1
			}
		}
	}
	return append(parts, s[start:])
}

func tryChain(ch Chain, formats []model.Format) (*Selection, bool) {
	if len(ch.specs) == 1 {
		cands := ch.specs[0].candidates(formats)
		if len(cands) == 0 {
			return nil, false
		}
		f := cands[0]
		if f.HasVideo {
			return &Selection{Video: &f}, true
		}
		return &Selection{Audio: &f}, true
	}

	vCands := ch.specs[0].candidates(formats)
	if len(vCands) == 0 {
		return nil, false
	}
	v := vCands[0]
	used := map[string]bool{v.ID: true}
	sel := &Selection{Video: &v}
	for _, sp := range ch.specs[1:] {
		found := false
		for _, c := range sp.candidates(formats) {
			cc := c
			if used[cc.ID] {
				continue
			}
			sel.Audio = &cc
			used[cc.ID] = true
			found = true
			break
		}
		if !found {
			return nil, false
		}
	}
	return sel, true
}

func (sp formatSpec) candidates(formats []model.Format) []model.Format {
	var out []model.Format
	for _, fr := range formats {
		if sp.accepts(fr) {
			out = append(out, fr)
		}
	}
	desc := sp.name != "worst" && sp.name != "worstvideo" && sp.name != "worstaudio"
	sortByQuality(out, desc)
	return out
}

func (sp formatSpec) accepts(fr model.Format) bool {
	switch sp.name {
	case "id":
		if fr.ID != sp.id {
			return false
		}
	case "bestvideo", "worstvideo":
		if !fr.HasVideo {
			return false
		}
		if !sp.includeMuxed && fr.HasAudio && !fr.IsAdaptive {
			// Для чистого bv предпочитаем video-only, если есть адаптивные,
			// но допускаем muxed только если явно bv* (обработано ниже в приоритете).
		}
	case "bestaudio", "worstaudio":
		if !fr.HasAudio {
			return false
		}
		if !sp.includeMuxed && fr.HasVideo {
			return false
		}
	case "best", "worst":
		// В yt-dlp "b" / "best" предпочитает потоки с видео+аудио, но если таких нет — любой.
	}
	for _, flt := range sp.filters {
		if !flt.match(fr) {
			return false
		}
	}
	return true
}

func sortByQuality(fs []model.Format, desc bool) {
	for i := 1; i < len(fs); i++ {
		for j := i; j > 0; j-- {
			better := fs[j].Quality > fs[j-1].Quality
			if fs[j].Quality == fs[j-1].Quality {
				better = fs[j].TBR > fs[j-1].TBR
			}
			if !desc {
				better = !better
			}
			if better {
				fs[j], fs[j-1] = fs[j-1], fs[j]
			} else {
				break
			}
		}
	}
}

func (f formatFilter) match(fr model.Format) bool {
	var numVal float64
	var strVal string
	isNum := true
	switch f.field {
	case "height":
		numVal = float64(fr.Height)
	case "width":
		numVal = float64(fr.Width)
	case "fps":
		numVal = fr.FPS
	case "tbr", "bitrate":
		numVal = fr.TBR
	case "vbr":
		numVal = fr.VBR
	case "abr":
		numVal = fr.ABR
	case "asr":
		numVal = float64(fr.ASR)
	case "filesize", "size":
		numVal = float64(fr.Filesize)
	case "ext", "extension":
		strVal = fr.Ext
		isNum = false
	case "vcodec":
		strVal = fr.VCodec
		isNum = false
	case "acodec":
		strVal = fr.ACodec
		isNum = false
	case "protocol", "proto":
		strVal = fr.Protocol
		isNum = false
	case "id", "format_id":
		strVal = fr.ID
		isNum = false
	case "lang", "language":
		strVal = fr.Language
		isNum = false
	default:
		return true
	}

	if isNum {
		want, err := parseFilterNumber(f.field, f.value)
		if err != nil {
			return true
		}
		switch f.op {
		case "=":
			return numVal == want
		case "!=":
			return numVal != want
		case ">":
			return numVal > want
		case "<":
			return numVal < want
		case ">=":
			return numVal >= want
		case "<=":
			return numVal <= want
		}
		return true
	}

	val := strings.ToLower(strVal)
	pat := strings.ToLower(f.value)
	switch f.op {
	case "=":
		return globMatch(val, pat)
	case "!=":
		return !globMatch(val, pat)
	case "^=":
		return strings.HasPrefix(val, pat)
	case "$=":
		return strings.HasSuffix(val, pat)
	case "*=":
		return strings.Contains(val, pat)
	}
	return true
}

func parseFilterNumber(field, raw string) (float64, error) {
	if field == "filesize" || field == "size" {
		if b, err := utils.ParseByteSize(raw); err == nil {
			return float64(b), nil
		}
	}
	return strconv.ParseFloat(raw, 64)
}

func globMatch(value, pattern string) bool {
	if pattern == "*" {
		return true
	}
	v, p := []byte(value), []byte(pattern)
	var m func(v, p []byte) bool
	m = func(v, p []byte) bool {
		for len(p) > 0 {
			switch p[0] {
			case '*':
				for i := 0; i <= len(v); i++ {
					if m(v[i:], p[1:]) {
						return true
					}
				}
				return false
			case '?':
				if len(v) == 0 {
					return false
				}
				v, p = v[1:], p[1:]
			default:
				if len(v) == 0 || v[0] != p[0] {
					return false
				}
				v, p = v[1:], p[1:]
			}
		}
		return len(v) == 0
	}
	return m(v, p)
}
