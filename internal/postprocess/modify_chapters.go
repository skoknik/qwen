// Редактирование и вырезка глав (--remove-chapters / --sponsorblock-remove),
// 1-to-1 аналог yt_dlp/postprocessor/modify_chapters.py.
package postprocess

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/godl/godl/internal/model"
)

// TimeRange — полуинтервал [Start, End) в секундах.
type TimeRange struct {
	Start float64
	End   float64
}

// ModifyChaptersPP удаляет главы, совпадающие с регулярными выражениями.
type ModifyChaptersPP struct {
	FFmpeg   *FFmpeg
	Patterns []*regexp.Regexp
}

// NewModifyChaptersPP компилирует список регулярных выражений для вырезки глав.
func NewModifyChaptersPP(ff *FFmpeg, patterns []string) (*ModifyChaptersPP, error) {
	var compiled []*regexp.Regexp
	for _, p := range patterns {
		re, err := regexp.Compile(p)
		if err != nil {
			return nil, fmt.Errorf("некорректный regex в --remove-chapters %q: %w", p, err)
		}
		compiled = append(compiled, re)
	}
	return &ModifyChaptersPP{FFmpeg: ff, Patterns: compiled}, nil
}

// Name возвращает имя постобработчика.
func (m *ModifyChaptersPP) Name() string { return "ModifyChapters" }

// KeepRanges вычисляет временные отрезки видео, которые следует оставить после вырезки глав.
func (m *ModifyChaptersPP) KeepRanges(chapters []model.Chapter, totalDuration float64) []TimeRange {
	var remove []TimeRange
	for _, ch := range chapters {
		if ch.EndTime <= ch.StartTime {
			continue
		}
		for _, re := range m.Patterns {
			if re.MatchString(ch.Title) {
				remove = append(remove, TimeRange{Start: ch.StartTime, End: ch.EndTime})
				break
			}
		}
	}
	if len(remove) == 0 {
		return nil
	}
	sort.Slice(remove, func(i, j int) bool { return remove[i].Start < remove[j].Start })

	var merged []TimeRange
	for _, r := range remove {
		if len(merged) == 0 || r.Start > merged[len(merged)-1].End {
			merged = append(merged, r)
		} else if r.End > merged[len(merged)-1].End {
			merged[len(merged)-1].End = r.End
		}
	}

	var keep []TimeRange
	cursor := 0.0
	for _, r := range merged {
		if r.Start > cursor+0.05 {
			keep = append(keep, TimeRange{Start: cursor, End: r.Start})
		}
		if r.End > cursor {
			cursor = r.End
		}
	}
	if totalDuration <= 0 || cursor < totalDuration-0.05 {
		keep = append(keep, TimeRange{Start: cursor, End: totalDuration})
	}
	return keep
}

// Run вырезает совпавшие главы с помощью ffmpeg concat demuxer.
func (m *ModifyChaptersPP) Run(ctx context.Context, filePath string, info *model.VideoInfo) (string, []string, error) {
	if info == nil || len(info.Chapters) == 0 || len(m.Patterns) == 0 {
		return filePath, nil, nil
	}
	keep := m.KeepRanges(info.Chapters, info.Duration)
	if len(keep) == 0 {
		return filePath, nil, nil
	}

	var concat strings.Builder
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		absPath = filePath
	}
	escaped := strings.ReplaceAll(absPath, "'", `'\''`)
	for _, seg := range keep {
		concat.WriteString(fmt.Sprintf("file '%s'\n", escaped))
		concat.WriteString(fmt.Sprintf("inpoint %.3f\n", seg.Start))
		if seg.End > 0 {
			concat.WriteString(fmt.Sprintf("outpoint %.3f\n", seg.End))
		}
	}

	listPath := filePath + ".concat.txt"
	if err := os.WriteFile(listPath, []byte(concat.String()), 0o644); err != nil {
		return filePath, nil, err
	}
	defer os.Remove(listPath)

	ext := filepath.Ext(filePath)
	tmpOut := strings.TrimSuffix(filePath, ext) + ".cut" + ext
	args := []string{
		"-y", "-hide_banner", "-loglevel", "error",
		"-f", "concat", "-safe", "0",
		"-i", listPath,
		"-c", "copy",
		tmpOut,
	}
	if err := m.FFmpeg.run(ctx, args); err != nil {
		_ = os.Remove(tmpOut)
		return filePath, nil, err
	}
	if err := os.Rename(tmpOut, filePath); err != nil {
		return filePath, nil, err
	}
	return filePath, nil, nil
}
