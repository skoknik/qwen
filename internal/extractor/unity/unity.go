// Package unity — экстрактор Unity Learn unity3d.com / learn.unity.com (1-to-1 аналог yt_dlp/extractor/unity.py).
package unity

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "unity" }

func (e *Extractor) Domains() []string {
	return []string{"unity3d.com", "learn.unity.com", "unity.com"}
}

var reUnityPath = regexp.MustCompile(`/(?:learn/tutorials/topics/[^/]+/|tutorial/)([a-z0-9-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reUnityPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	slug := "unity"
	if m := reUnityPath.FindStringSubmatch(u.Path); m != nil {
		slug = m[1]
	}
	apiURL := fmt.Sprintf("https://learn.unity.com/api/tutorials/%s", url.PathEscape(slug))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Unity: %w", err)
	}
	return ParseTutorialJSON(raw, slug, u.String())
}

type unityTutorial struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLS         string  `json:"hls"`
	MP4         string  `json:"mp4"`
}

// ParseTutorialJSON разбирает JSON-метаданные урока Unity Learn.
func ParseTutorialJSON(raw, slug, pageURL string) (*model.VideoInfo, error) {
	var tut unityTutorial
	if err := json.Unmarshal([]byte(raw), &tut); err != nil {
		return nil, fmt.Errorf("разбор JSON Unity: %w", err)
	}
	id := slug
	if tut.ID != "" {
		id = tut.ID
	}
	var formats []model.Format
	if tut.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "unity-hls",
			URL:      tut.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if tut.MP4 != "" {
		formats = append(formats, model.Format{
			ID:       "unity-mp4",
			URL:      tut.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Unity %s не найдены", id)
	}
	title := tut.Title
	if title == "" {
		title = "Unity " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: tut.Description,
		Duration:    tut.Duration,
		Thumbnail:   tut.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "unity",
		Formats:     formats,
	}, nil
}
