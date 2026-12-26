// Package umg — экстрактор Universal Music Germany universal-music.de (1-to-1 аналог yt_dlp/extractor/umg.py).
package umg

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "umg" }

func (e *Extractor) Domains() []string {
	return []string{"universal-music.de", "www.universal-music.de"}
}

var reUMGID = regexp.MustCompile(`/videos/[^/]+-(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reUMGID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "umg"
	if m := reUMGID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://graphql.universal-music.de/api/video/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("UMG: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type umgVideo struct {
	Headline string  `json:"headline"`
	Artist   string  `json:"artist"`
	Duration float64 `json:"duration"`
	HLSURL   string  `json:"hlsUrl"`
	MP4URL   string  `json:"mp4Url"`
}

// ParseVideoJSON разбирает JSON-данные музыкального клипа Universal Music Germany.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v umgVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON UMG: %w", err)
	}
	var formats []model.Format
	if v.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "umg-hls",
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
			ID:       "umg-mp4",
			URL:      v.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки UMG %s не найдены", id)
	}
	title := strings.TrimSpace(v.Headline)
	if title == "" {
		title = "UMG " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   v.Artist,
		Duration:   v.Duration,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "umg",
		Formats:    formats,
	}, nil
}
