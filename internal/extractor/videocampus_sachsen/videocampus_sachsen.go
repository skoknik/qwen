// Package videocampus_sachsen — экстрактор Videocampus Sachsen (университеты Саксонии) videocampus.sachsen.de (1-to-1 аналог yt_dlp/extractor/videocampus_sachsen.py).
package videocampus_sachsen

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

func (e *Extractor) Name() string { return "videocampus_sachsen" }

func (e *Extractor) Domains() []string {
	return []string{"videocampus.sachsen.de", "www.videocampus.sachsen.de"}
}

var reVCSPath = regexp.MustCompile(`/video/[^/]+/([0-9a-f]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reVCSPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "vcs"
	if m := reVCSPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://videocampus.sachsen.de/api/video/%s.json", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("VideocampusSachsen: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type vcsVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hlsUrl"`
	MP4URL      string  `json:"mp4Url"`
}

// ParseVideoJSON разбирает JSON-метаданные лекции Videocampus Sachsen.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v vcsVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON VideocampusSachsen: %w", err)
	}
	var formats []model.Format
	if v.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "vcs-hls",
			URL:      v.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if v.MP4URL != "" {
		formats = append(formats, model.Format{
			ID:       "vcs-mp4",
			URL:      v.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки VideocampusSachsen %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "Videocampus Sachsen " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "videocampus_sachsen",
		Formats:     formats,
	}, nil
}
