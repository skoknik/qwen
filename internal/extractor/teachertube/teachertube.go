// Package teachertube — экстрактор TeacherTube teachertube.com (1-to-1 аналог yt_dlp/extractor/teachertube.py).
package teachertube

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

func (e *Extractor) Name() string { return "teachertube" }

func (e *Extractor) Domains() []string {
	return []string{"teachertube.com", "www.teachertube.com"}
}

var reTTPath = regexp.MustCompile(`/(?:video|audio)/[a-z0-9-]+-(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTTPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "teachertube"
	if m := reTTPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.teachertube.com/api/media/%s.json", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("TeacherTube: %w", err)
	}
	return ParseMediaJSON(raw, id, u.String())
}

type ttMedia struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	MP4URL      string  `json:"mp4Url"`
	MP3URL      string  `json:"mp3Url"`
}

// ParseMediaJSON разбирает JSON-метаданные TeacherTube.
func ParseMediaJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v ttMedia
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON TeacherTube: %w", err)
	}
	var formats []model.Format
	if v.MP4URL != "" {
		formats = append(formats, model.Format{
			ID:       "tt-mp4",
			URL:      v.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if v.MP3URL != "" {
		formats = append(formats, model.Format{
			ID:       "tt-mp3",
			URL:      v.MP3URL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  128,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки TeacherTube %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "TeacherTube " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "teachertube",
		Formats:     formats,
	}, nil
}
