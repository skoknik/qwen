// Package philharmoniedeparis — экстрактор Philharmonie de Paris live.philharmoniedeparis.fr (1-to-1 аналог yt_dlp/extractor/philharmoniedeparis.py).
package philharmoniedeparis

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

func (e *Extractor) Name() string { return "philharmoniedeparis" }

func (e *Extractor) Domains() []string {
	return []string{"live.philharmoniedeparis.fr", "philharmoniedeparis.fr"}
}

var rePhilPath = regexp.MustCompile(`/concert/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePhilPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "philharmoniedeparis"
	if m := rePhilPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://live.philharmoniedeparis.fr/misc/Playlist.ashx?id=%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("PhilharmonieDeParis: %w", err)
	}
	return ParsePlaylistJSON(raw, id, u.String())
}

type philPlaylist struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	Files       struct {
		Mobile struct {
			File string `json:"file"`
		} `json:"mobile"`
		Desktop struct {
			File string `json:"file"`
		} `json:"desktop"`
	} `json:"files"`
}

// ParsePlaylistJSON разбирает JSON-плейлист концерта Парижской филармонии.
func ParsePlaylistJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var p philPlaylist
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		return nil, fmt.Errorf("разбор JSON PhilharmonieDeParis: %w", err)
	}
	var formats []model.Format
	if p.Files.Desktop.File != "" {
		formats = append(formats, model.Format{
			ID:       "desktop-hls",
			URL:      p.Files.Desktop.File,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if p.Files.Mobile.File != "" {
		formats = append(formats, model.Format{
			ID:       "mobile-hls",
			URL:      p.Files.Mobile.File,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки PhilharmonieDeParis %s не найдены", id)
	}
	title := p.Title
	if title == "" {
		title = "Philharmonie de Paris " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: p.Description,
		Duration:    p.Duration,
		Thumbnail:   p.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "philharmoniedeparis",
		Formats:     formats,
	}, nil
}
