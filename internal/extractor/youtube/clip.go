// Клипы YouTube (/clip/Ugkx...), 1-to-1 аналог yt_dlp/extractor/youtube/_clip.py.
package youtube

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
	"github.com/godl/godl/internal/utils"
)

var reClipID = regexp.MustCompile(`^/clip/([A-Za-z0-9_-]+)`)

// IsClipURL проверяет, является ли URL ссылкой на YouTube Clip.
func IsClipURL(u *url.URL) bool {
	return reClipID.MatchString(u.Path)
}

// ExtractClip извлекает YouTube Clip, определяя исходный videoId и границы [start, end] клипа.
func (e *Extractor) ExtractClip(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reClipID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("некорректный URL клипа YouTube: %s", u)
	}
	clipID := m[1]
	if opts == nil {
		opts = &extractor.Options{Client: utils.NewClient()}
	}
	htmlBytes, err := opts.Client.GetContext(ctx, u.String(), map[string]string{
		"Cookie": "CONSENT=YES+1",
	})
	if err != nil {
		return nil, fmt.Errorf("загрузка страницы клипа: %w", err)
	}
	rawJSON, err := utils.ExtractJSONObject(string(htmlBytes), "ytInitialPlayerResponse")
	if err != nil {
		return nil, fmt.Errorf("ytInitialPlayerResponse клипа не найден: %w", err)
	}
	var root map[string]any
	if err := json.Unmarshal(rawJSON, &root); err != nil {
		return nil, err
	}
	videoID := utils.TraverseString(root, "videoDetails", "videoId")
	if videoID == "" {
		return nil, fmt.Errorf("не удалось определить исходный videoId клипа %s", clipID)
	}
	startMs, _ := strconv.ParseFloat(utils.TraverseString(root, "clipConfig", "startTimeMs"), 64)
	endMs, _ := strconv.ParseFloat(utils.TraverseString(root, "clipConfig", "endTimeMs"), 64)

	watchURL, _ := url.Parse("https://www.youtube.com/watch?v=" + videoID)
	info, err := e.Extract(ctx, watchURL, opts)
	if err != nil {
		return nil, err
	}
	info.ID = clipID
	info.Extractor = "youtube:clip"
	info.URL = u.String()
	info.WebpageURL = u.String()
	if endMs > startMs {
		info.Duration = (endMs - startMs) / 1000.0
		info.Chapters = append(info.Chapters, model.Chapter{
			Title:     strings.TrimSpace(info.Title),
			StartTime: startMs / 1000.0,
			EndTime:   endMs / 1000.0,
		})
	}
	return info, nil
}
