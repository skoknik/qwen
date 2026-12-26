// Package eggs — экстрактор Eggs Music eggs.mu (1-to-1 аналог yt_dlp/extractor/eggs.py).
package eggs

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

func (e *Extractor) Name() string { return "eggs" }

func (e *Extractor) Domains() []string {
	return []string{"eggs.mu", "www.eggs.mu"}
}

var reEggsID = regexp.MustCompile(`/artist/[^/?#]+/song/([a-f0-9-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reEggsID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "eggs"
	if m := reEggsID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://eggs.mu/api/v1/songs/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Eggs: %w", err)
	}
	return ParseSongJSON(raw, id, u.String())
}

type eggsSong struct {
	Title     string  `json:"title"`
	Artist    string  `json:"artist"`
	Duration  float64 `json:"duration"`
	Thumbnail string  `json:"thumbnail"`
	HLSURL    string  `json:"hls_url"`
	AudioURL  string  `json:"audio_url"`
}

// ParseSongJSON разбирает JSON-данные трека Eggs.
func ParseSongJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var s eggsSong
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return nil, fmt.Errorf("разбор JSON Eggs: %w", err)
	}
	var formats []model.Format
	if s.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "eggs-hls",
			URL:      s.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: false,
			HasAudio: true,
			Quality:  320,
		})
	}
	if s.AudioURL != "" {
		formats = append(formats, model.Format{
			ID:       "eggs-audio",
			URL:      s.AudioURL,
			Ext:      "m4a",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  256,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("аудио Eggs %s не найдено", id)
	}
	title := s.Title
	if title == "" {
		title = "Eggs " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   s.Artist,
		Duration:   s.Duration,
		Thumbnail:  s.Thumbnail,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "eggs",
		Formats:    formats,
	}, nil
}
