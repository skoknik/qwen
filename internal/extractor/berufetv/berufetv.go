// Package berufetv — экстрактор BERUFE.TV (Bundesagentur für Arbeit) berufe.tv (1-to-1 аналог yt_dlp/extractor/berufetv.py).
package berufetv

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

func (e *Extractor) Name() string { return "berufetv" }

func (e *Extractor) Domains() []string {
	return []string{"berufe.tv", "www.berufe.tv", "web.arbeitsagentur.de"}
}

var reBerufePath = regexp.MustCompile(`/berufetv/film/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBerufePath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "berufetv"
	if m := reBerufePath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://rest.arbeitsagentur.de/infosysbub/bnet-berufetv/pc/v1/filme/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("BerufeTV: %w", err)
	}
	return ParseFilmJSON(raw, id, u.String())
}

type berufeFilm struct {
	Titel        string  `json:"titel"`
	Beschreibung string  `json:"beschreibung"`
	Dauer        float64 `json:"dauer"`
	Vorschaubild string  `json:"vorschaubild"`
	StreamURL    string  `json:"streamUrl"`
}

// ParseFilmJSON разбирает JSON-метаданные образовательного фильма BERUFE.TV.
func ParseFilmJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var f berufeFilm
	if err := json.Unmarshal([]byte(raw), &f); err != nil {
		return nil, fmt.Errorf("разбор JSON BerufeTV: %w", err)
	}
	if f.StreamURL == "" {
		return nil, fmt.Errorf("видеопоток BerufeTV %s не найден", id)
	}
	title := f.Titel
	if title == "" {
		title = "BERUFE.TV " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: f.Beschreibung,
		Duration:    f.Dauer,
		Thumbnail:   f.Vorschaubild,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "berufetv",
		Formats: []model.Format{{
			ID:       "berufetv-hls",
			URL:      f.StreamURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
