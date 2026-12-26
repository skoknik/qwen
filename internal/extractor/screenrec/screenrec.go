// Package screenrec — экстрактор ScreenRec screenrec.com (1-to-1 аналог yt_dlp/extractor/screenrec.py).
package screenrec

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

func (e *Extractor) Name() string { return "screenrec" }

func (e *Extractor) Domains() []string {
	return []string{"screenrec.com", "www.screenrec.com"}
}

var reScreenRecID = regexp.MustCompile(`/share/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reScreenRecID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "screenrec"
	if m := reScreenRecID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://screenrec.com/api/share/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("ScreenRec: %w", err)
	}
	return ParseShareJSON(raw, id, u.String())
}

type screenRecShare struct {
	Title     string  `json:"title"`
	Duration  float64 `json:"duration"`
	Thumbnail string  `json:"thumbnail"`
	HLSURL    string  `json:"hls_url"`
	MP4URL    string  `json:"mp4_url"`
}

// ParseShareJSON разбирает JSON-метаданные записи ScreenRec.
func ParseShareJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var s screenRecShare
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return nil, fmt.Errorf("разбор JSON ScreenRec: %w", err)
	}
	var formats []model.Format
	if s.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "screenrec-hls",
			URL:      s.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if s.MP4URL != "" {
		formats = append(formats, model.Format{
			ID:       "screenrec-mp4",
			URL:      s.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("запись ScreenRec %s не найдена", id)
	}
	title := s.Title
	if title == "" {
		title = "ScreenRec " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Duration:   s.Duration,
		Thumbnail:  s.Thumbnail,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "screenrec",
		Formats:    formats,
	}, nil
}
