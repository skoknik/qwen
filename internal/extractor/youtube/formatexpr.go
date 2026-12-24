package youtube

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/godl/godl/internal/model"
)

// Селектор формата — порт синтаксиса -f из yt-dlp (упрощённый, но совместимый
// с типовыми выражениями).
//
// Поддерживается:
//   - "best", "worst", "bestvideo+bestaudio", "bv+ba", "b"
//   - "<format_id>" (itag)
//   - альтернативы через "/" и склейка через "+"
//   - фильтры [field<op><value], например [height<=720][ext=mp4]
//     поля: height width ext vcodec acodec fps tbr filesize; операторы = != > < >= <=
//     строковые значения поддерживают glob (* h264*)

type formatSpec struct {
	name    string // best|worst|bestvideo|bestaudio|id
	id      string
	filters []formatFilter
}

type formatFilter struct {
	field string
	op    string
	value string
}

type formatChain struct {
	specs []formatSpec
}

// ParseFormatSelector разбирает выражение селектора.
func ParseFormatSelector(sel string) ([]formatChain, error) {
	if strings.TrimSpace(sel) == "" {
		sel = "best"
	}
	var chains []formatChain
	for _, alt := range splitUnescaped(sel, '/') {
		var chain formatChain
		for _, part := range splitUnescaped(alt, '+') {
			spec, err := parseFormatSpec(strings.TrimSpace(part))
			if err != nil {
				return nil, err
			}
			chain.specs = append(chain.specs, spec)
		}
		if len(chain.specs) == 0 {
			return nil, fmt.Errorf("пустая альтернатива в %q", sel)
		}
		chains = append(chains, chain)
	}
	return chains, nil
}

var reFilter = regexp.MustCompile(`\[([a-zA-Z_]+)(<=|>=|!=|=|<|>)([^\]]*)\]`)

func parseFormatSpec(s string) (formatSpec, error) {
	sp := formatSpec{}
	fm := reFilter.FindAllStringSubmatch(s, -1)
	for _, m := range fm {
		sp.filters = append(sp.filters, formatFilter{strings.ToLower(m[1]), m[2], m[3]})
	}
	base := reFilter.ReplaceAllString(s, "")
	switch base {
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
		if isIDRe.MatchString(base) {
			sp.name = "id"
			sp.id = base
		} else {
			return sp, fmt.Errorf("неизвестный селектор формата %q", s)
		}
	}
	return sp, nil
}

var isIDRe = regexp.MustCompile(`^[0-9a-zA-Z\-_.]+$`)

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
	case "id", "format_id":
		strVal = fr.ID
		isNum = false
	default:
		return true
	}
	if isNum {
		want, err := strconv.ParseFloat(f.value, 64)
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
	}
	switch f.op {
	case "=":
		return globMatch(strVal, f.value)
	case "!=":
		return !globMatch(strVal, f.value)
	}
	return true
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

func (sp formatSpec) candidates(formats []model.Format) []model.Format {
	var out []model.Format
	for _, fr := range formats {
		if !sp.accepts(fr) {
			continue
		}
		out = append(out, fr)
	}
	// сортировка по качеству desc для best, asc для worst
	sortByQuality(out, sp.name != "worst" && sp.name != "worstvideo" && sp.name != "worstaudio")
	return out
}

func sortByQuality(fs []model.Format, desc bool) {
	for i := 1; i < len(fs); i++ {
		for j := i; j > 0; j-- {
			better := fs[j].Quality > fs[j-1].Quality
			if !desc {
				better = fs[j].Quality < fs[j-1].Quality
			}
			if better {
				fs[j], fs[j-1] = fs[j-1], fs[j]
			} else {
				break
			}
		}
	}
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
	case "bestaudio", "worstaudio":
		if !fr.HasAudio {
			return false
		}
	case "best", "worst":
	}
	for _, f := range sp.filters {
		if !f.match(fr) {
			return false
		}
	}
	return true
}

// Selection — выбранные форматы: либо один прогрессивный, либо видео+аудио пара.
type Selection struct {
	Video *model.Format
	Audio *model.Format // может быть nil
}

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

// PickFormat выбирает форматы по селектору (аналог select_formats).
// Приоритет внутри альтернативы: сначала одиночные прогрессивные форматы,
// затем комбинация видео+аудио.
func PickFormat(info *model.VideoInfo, selector string) (*Selection, error) {
	chains, err := ParseFormatSelector(selector)
	if err != nil {
		return nil, err
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("нет доступных форматов")
	}
	for _, ch := range chains {
		if sel, ok := tryChain(ch, info.Formats); ok {
			return sel, nil
		}
	}
	return nil, fmt.Errorf("ни один формат не подходит под селектор %q (см. -F)", selector)
}

func tryChain(ch formatChain, formats []model.Format) (*Selection, bool) {
	if len(ch.specs) == 1 {
		cands := ch.specs[0].candidates(formats)
		if len(cands) == 0 {
			return nil, false
		}
		f := cands[0]
		if f.HasVideo && f.HasAudio {
			return &Selection{Video: &f}, true
		}
		if f.HasVideo {
			return &Selection{Video: &f}, true
		}
		return &Selection{Audio: &f}, true
	}
	// два и более спека: первый считаем видео, остальные аудио
	vCands := ch.specs[0].candidates(formats)
	if len(vCands) == 0 {
		return nil, false
	}
	used := map[string]bool{vCands[0].ID: true}
	sel := &Selection{Video: &vCands[0]}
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
