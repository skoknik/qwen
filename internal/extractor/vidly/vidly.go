// Package vidly — экстрактор Vid.ly vid.ly (1-to-1 аналог yt_dlp/extractor/vidly.py).
package vidly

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

func (e *Extractor) Name() string { return "vidly" }

func (e *Extractor) Domains() []string {
	return []string{"vid.ly", "www.vid.ly"}
}

var reVidlyID = regexp.MustCompile(`^/([a-zA-Z0-9]{5,12})$`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reVidlyID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "vidly"
	if m := reVidlyID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://vid.ly/api/media/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Vid.ly: %w", err)
	}
	return ParseMediaJSON(raw, id, u.String())
}

type vidlyMedia struct {
	Title    string  `json:"title"`
	Duration float64 `json:"duration"`
	Poster   string  `json:"poster"`
	HLSURL   string  `json:"hls_url"`
	MP4URL   string  `json:"mp4_url"`
}

// ParseMediaJSON разбирает JSON-метаданные Vid.ly.
func ParseMediaJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var m vidlyMedia
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, fmt.Errorf("разбор JSON Vid.ly: %w", err)
	}
	var formats []model.Format
	if m.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "vidly-hls",
			URL:      m.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if m.MP4URL != "" {
		formats = append(formats, model.Format{
			ID:       "vidly-mp4",
			URL:      m.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Vid.ly %s не найдены", id)
	}
	title := m.Title
	if title == "" {
		title = "Vid.ly " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Duration:   m.Duration,
		Thumbnail:  m.Poster,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "vidly",
		Formats:    formats,
	}, nil
}
