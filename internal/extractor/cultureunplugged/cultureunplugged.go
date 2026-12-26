// Package cultureunplugged — экстрактор Culture Unplugged cultureunplugged.com (1-to-1 аналог yt_dlp/extractor/cultureunplugged.py).
package cultureunplugged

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

func (e *Extractor) Name() string { return "cultureunplugged" }

func (e *Extractor) Domains() []string {
	return []string{"cultureunplugged.com", "www.cultureunplugged.com"}
}

var reCUPath = regexp.MustCompile(`/documentary/watch-online/play/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCUPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "cultureunplugged"
	if m := reCUPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.cultureunplugged.com/movie-data/cu-%s.json", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("CultureUnplugged: %w", err)
	}
	return ParseMovieJSON(raw, id, u.String())
}

type cuMovie struct {
	Title    string  `json:"title"`
	Synopsis string  `json:"synopsis"`
	Producer string  `json:"producer"`
	Duration float64 `json:"duration"`
	Thumb    string  `json:"largeThumb"`
	URL      string  `json:"url"`
}

// ParseMovieJSON разбирает JSON документального фильма Culture Unplugged.
func ParseMovieJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var mv cuMovie
	if err := json.Unmarshal([]byte(raw), &mv); err != nil {
		return nil, fmt.Errorf("разбор JSON CultureUnplugged: %w", err)
	}
	if mv.URL == "" {
		return nil, fmt.Errorf("видеопоток CultureUnplugged %s не найден", id)
	}
	title := mv.Title
	if title == "" {
		title = "Culture Unplugged " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: mv.Synopsis,
		Uploader:    mv.Producer,
		Duration:    mv.Duration,
		Thumbnail:   mv.Thumb,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "cultureunplugged",
		Formats: []model.Format{{
			ID:       "cu-mp4",
			URL:      mv.URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}
