// Package srmediathek — экстрактор SR Mediathek sr-mediathek.de (1-to-1 аналог yt_dlp/extractor/srmediathek.py).
package srmediathek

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

func (e *Extractor) Name() string { return "srmediathek" }

func (e *Extractor) Domains() []string {
	return []string{"sr-mediathek.de", "www.sr-mediathek.de", "sr-mediathek.sr-online.de"}
}

var reSRID = regexp.MustCompile(`id=(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return u.Query().Get("id") != "" || reSRID.MatchString(u.RawQuery)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("id")
	if id == "" {
		return nil, fmt.Errorf("не удалось извлечь ID SR Mediathek из %s", u)
	}
	apiURL := "https://www.sr-mediathek.de/sr_player/mc.php?id=" + url.QueryEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("SR Mediathek API: %w", err)
	}
	return ParseMediaJSON(raw, id, u.String())
}

type srMedia struct {
	Title       string  `json:"_title"`
	Description string  `json:"_description"`
	Duration    float64 `json:"_duration"`
	Thumbnail   string  `json:"_previewImage"`
	MediaArray  []struct {
		MediaStreamArray []struct {
			Stream  string `json:"_stream"`
			Quality int    `json:"_quality"`
		} `json:"_mediaStreamArray"`
	} `json:"_mediaArray"`
}

// ParseMediaJSON разбирает JSON-конфигурацию SR Mediathek.
func ParseMediaJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var m srMedia
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("разбор JSON SR Mediathek: %w", err)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       m.Title,
		Description: m.Description,
		Duration:    m.Duration,
		Thumbnail:   m.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "srmediathek",
	}
	for i, ma := range m.MediaArray {
		for j, s := range ma.MediaStreamArray {
			if s.Stream == "" {
				continue
			}
			info.Formats = append(info.Formats, model.Format{
				ID:       fmt.Sprintf("sr-%d-%d", i, j),
				URL:      s.Stream,
				Ext:      "mp4",
				Protocol: "https",
				HasVideo: true,
				HasAudio: true,
				Quality:  10000 + s.Quality*240,
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки SR Mediathek %s не найдены", id)
	}
	return info, nil
}
