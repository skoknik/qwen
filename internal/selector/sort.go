package selector

import (
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/godl/godl/internal/model"
	"github.com/godl/godl/internal/utils"
)

// SortField описывает один критерий сортировки из выражения -S / --format-sort.
// Примеры: "res:1080", "+size", "codec:h264", "ext:mp4:m4a", "fps".
type SortField struct {
	Name      string
	Ascending bool     // префикс "+" инвертирует порядок (меньше — лучше)
	Targets   []string // предпочтительные значения после ":" (например res:1080 или ext:mp4:m4a)
}

// DefaultFormatSortOrder соответствует стандартной матрице приоритетов yt-dlp.
var DefaultFormatSortOrder = []string{
	"hasvid",
	"quality",
	"res",
	"fps",
	"vcodec",
	"acodec",
	"size",
	"br",
	"asr",
	"proto",
	"ext",
	"vbr",
	"abr",
	"id",
}

// ParseFormatSort разбирает строку -S / --format-sort (например "res:1080,fps,codec:h264,+size").
func ParseFormatSort(spec string) []SortField {
	var fields []SortField
	seen := map[string]bool{}

	for _, raw := range strings.Split(spec, ",") {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		sf := SortField{}
		if strings.HasPrefix(raw, "+") {
			sf.Ascending = true
			raw = strings.TrimPrefix(raw, "+")
		}
		parts := strings.Split(raw, ":")
		sf.Name = normalizeSortFieldName(parts[0])
		if sf.Name == "" {
			continue
		}
		for _, t := range parts[1:] {
			t = strings.TrimSpace(t)
			if t != "" {
				sf.Targets = append(sf.Targets, strings.ToLower(t))
			}
		}
		fields = append(fields, sf)
		seen[sf.Name] = true
	}

	for _, def := range DefaultFormatSortOrder {
		if !seen[def] {
			fields = append(fields, SortField{Name: def})
		}
	}
	return fields
}

func normalizeSortFieldName(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "hasvid", "has_video":
		return "hasvid"
	case "lang", "language":
		return "lang"
	case "quality":
		return "quality"
	case "res", "height", "resolution":
		return "res"
	case "fps":
		return "fps"
	case "hdr":
		return "hdr"
	case "vcodec", "codec":
		return "vcodec"
	case "acodec":
		return "acodec"
	case "size", "filesize", "fs", "filesize_approx":
		return "size"
	case "br", "tbr":
		return "br"
	case "vbr":
		return "vbr"
	case "abr":
		return "abr"
	case "asr":
		return "asr"
	case "proto", "protocol":
		return "proto"
	case "ext":
		return "ext"
	case "vext":
		return "vext"
	case "aext":
		return "aext"
	case "id", "format_id":
		return "id"
	default:
		return strings.ToLower(strings.TrimSpace(name))
	}
}

// SortFormats возвращает копию списка formats, отсортированную от лучшего к худшему
// согласно матрице -S / --format-sort, и обновляет эвристический Quality для совместимости с Pick.
func SortFormats(formats []model.Format, spec string) []model.Format {
	out := make([]model.Format, len(formats))
	copy(out, formats)
	if len(out) <= 1 {
		return out
	}
	fields := ParseFormatSort(spec)
	sort.SliceStable(out, func(i, j int) bool {
		return compareFormatsByMatrix(out[i], out[j], fields) > 0
	})
	// Переназначаем Quality в порядке убывания, чтобы selector.Pick соблюдал порядок -S.
	base := len(out) * 10
	for i := range out {
		out[i].Quality = base - i*10
	}
	return out
}

// PickSorted применяет -S (--format-sort), если задан sortSpec, а затем выбирает форматы через Pick.
func PickSorted(info *model.VideoInfo, formatExpr, sortSpec string) (*Selection, error) {
	if info == nil {
		return Pick(nil, formatExpr)
	}
	if strings.TrimSpace(sortSpec) == "" {
		return Pick(info, formatExpr)
	}
	cp := *info
	cp.Formats = SortFormats(info.Formats, sortSpec)
	return Pick(&cp, formatExpr)
}

func compareFormatsByMatrix(a, b model.Format, fields []SortField) int {
	for _, f := range fields {
		sa := scoreFormatField(a, f)
		sb := scoreFormatField(b, f)
		if sa == sb {
			continue
		}
		if f.Ascending {
			if sa < sb {
				return 1
			}
			return -1
		}
		if sa > sb {
			return 1
		}
		return -1
	}
	return 0
}

func scoreFormatField(f model.Format, sf SortField) float64 {
	switch sf.Name {
	case "hasvid":
		if f.HasVideo {
			return 1
		}
		return 0
	case "quality":
		return float64(f.Quality)
	case "res":
		h := float64(f.Height)
		if h == 0 && f.Width > 0 {
			h = float64(f.Width) * 9 / 16
		}
		return scoreNumericWithTarget(h, sf.Targets)
	case "fps":
		return scoreNumericWithTarget(f.FPS, sf.Targets)
	case "size":
		return scoreNumericWithTarget(float64(f.Filesize), sf.Targets)
	case "br":
		return scoreNumericWithTarget(f.TBR, sf.Targets)
	case "vbr":
		return scoreNumericWithTarget(f.VBR, sf.Targets)
	case "abr":
		return scoreNumericWithTarget(f.ABR, sf.Targets)
	case "asr":
		return scoreNumericWithTarget(float64(f.ASR), sf.Targets)
	case "hdr":
		return scoreHDR(f)
	case "vcodec":
		if len(sf.Targets) > 0 {
			return scorePreferredPrefix(strings.ToLower(f.VCodec), sf.Targets)
		}
		return scoreDefaultVCodec(f.VCodec)
	case "acodec":
		if len(sf.Targets) > 0 {
			return scorePreferredPrefix(strings.ToLower(f.ACodec), sf.Targets)
		}
		return scoreDefaultACodec(f.ACodec)
	case "ext":
		if len(sf.Targets) > 0 {
			return scorePreferredExact(strings.ToLower(f.Ext), sf.Targets)
		}
		return scoreDefaultExt(f.Ext)
	case "vext":
		if !f.HasVideo {
			return -1
		}
		if len(sf.Targets) > 0 {
			return scorePreferredExact(strings.ToLower(f.Ext), sf.Targets)
		}
		return scoreDefaultExt(f.Ext)
	case "aext":
		if !f.HasAudio {
			return -1
		}
		if len(sf.Targets) > 0 {
			return scorePreferredExact(strings.ToLower(f.Ext), sf.Targets)
		}
		return scoreDefaultExt(f.Ext)
	case "proto":
		p := strings.ToLower(f.Protocol)
		if len(sf.Targets) > 0 {
			return scorePreferredPrefix(p, sf.Targets)
		}
		return scoreDefaultProto(p)
	case "lang":
		if len(sf.Targets) > 0 {
			return scorePreferredPrefix(strings.ToLower(f.Language), sf.Targets)
		}
		if f.Language != "" {
			return 1
		}
		return 0
	case "id":
		if len(sf.Targets) > 0 {
			return scorePreferredExact(strings.ToLower(f.ID), sf.Targets)
		}
		if n, err := strconv.ParseFloat(f.ID, 64); err == nil {
			return n
		}
		return 0
	default:
		return 0
	}
}

// scoreNumericWithTarget реализует yt-dlp-логику ":target" (например res:1080):
// форматы <= target приоритетнее форматов > target, а среди них ближе всего к target.
func scoreNumericWithTarget(val float64, targets []string) float64 {
	if len(targets) == 0 {
		return val
	}
	target, ok := parseSortNumber(targets[0])
	if !ok {
		return val
	}
	if val <= 0 {
		return -1e15
	}
	if val <= target {
		// Чем ближе к target снизу, тем выше (val == target -> +1e12).
		return 1e12 - (target - val)
	}
	// Превышающие target получают меньший приоритет, чем <= target; ближе к target лучше.
	return -math.Abs(val - target)
}

func parseSortNumber(s string) (float64, bool) {
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f, true
	}
	if n, err := utils.ParseByteSize(s); err == nil && n > 0 {
		return float64(n), true
	}
	return 0, false
}

func scorePreferredPrefix(val string, targets []string) float64 {
	if val == "" {
		return -1
	}
	for i, t := range targets {
		if t == "h264" || t == "avc" {
			if strings.HasPrefix(val, "avc") || strings.Contains(val, "h264") || strings.Contains(val, "264") {
				return float64(len(targets) - i)
			}
		} else if t == "h265" || t == "hevc" {
			if strings.HasPrefix(val, "hev") || strings.HasPrefix(val, "hvc") || strings.Contains(val, "265") {
				return float64(len(targets) - i)
			}
		} else if strings.HasPrefix(val, t) || strings.Contains(val, t) {
			return float64(len(targets) - i)
		}
	}
	return 0
}

func scorePreferredExact(val string, targets []string) float64 {
	if val == "" {
		return -1
	}
	for i, t := range targets {
		if val == t {
			return float64(len(targets) - i)
		}
	}
	return 0
}

func scoreHDR(f model.Format) float64 {
	s := strings.ToLower(f.VCodec + " " + f.Label)
	switch {
	case strings.Contains(s, "dvhe") || strings.Contains(s, "dvh1") || strings.Contains(s, "dolby"):
		return 4
	case strings.Contains(s, "hdr10+") || strings.Contains(s, "hdr10"):
		return 3
	case strings.Contains(s, "hlg") || strings.Contains(s, "hdr"):
		return 2
	default:
		return 1
	}
}

func scoreDefaultVCodec(vc string) float64 {
	v := strings.ToLower(vc)
	switch {
	case strings.HasPrefix(v, "av01"):
		return 6
	case strings.HasPrefix(v, "vp9") || strings.HasPrefix(v, "vp09"):
		return 5
	case strings.HasPrefix(v, "hev") || strings.HasPrefix(v, "hvc") || strings.Contains(v, "265"):
		return 4
	case strings.HasPrefix(v, "avc") || strings.Contains(v, "264"):
		return 3
	case strings.HasPrefix(v, "vp8"):
		return 2
	case v != "" && v != "none":
		return 1
	default:
		return 0
	}
}

func scoreDefaultACodec(ac string) float64 {
	a := strings.ToLower(ac)
	switch {
	case strings.Contains(a, "flac") || strings.Contains(a, "alac"):
		return 6
	case strings.Contains(a, "opus"):
		return 5
	case strings.Contains(a, "mp4a") || strings.Contains(a, "aac"):
		return 4
	case strings.Contains(a, "vorbis"):
		return 3
	case strings.Contains(a, "mp3"):
		return 2
	case a != "" && a != "none":
		return 1
	default:
		return 0
	}
}

func scoreDefaultExt(ext string) float64 {
	switch strings.ToLower(ext) {
	case "mp4", "m4a":
		return 5
	case "webm":
		return 4
	case "mkv":
		return 3
	case "mp3", "opus", "ogg":
		return 2
	default:
		return 1
	}
}

func scoreDefaultProto(proto string) float64 {
	switch proto {
	case "https", "http", "":
		return 5
	case "http_dash_segments", "dash":
		return 4
	case "m3u8_native", "m3u8", "hls":
		return 3
	case "rtmp", "rtmps":
		return 2
	default:
		return 1
	}
}
