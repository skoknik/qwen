// Package rtvs — экстрактор RTVS (Словацкое телерадиовещание) rtvs.sk (1-to-1 аналог yt_dlp/extractor/rtvs.py).
package rtvs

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

func (e *Extractor) Name() string { return "rtvs" }

func (e *Extractor) Domains() []string {
	return []string{"rtvs.sk", "www.rtvs.sk", "stvr.sk", "www.stvr.sk"}
}

var reRTVSPath = regexp.MustCompile(`/televizia/archiv/\d+/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRTVSPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "rtvs"
	if m := reRTVSPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.rtvs.sk/json/archive5f.json?id=%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("RTVS: %w", err)
	}
	return ParseArchiveJSON(raw, id, u.String())
}

type rtvsArchive struct {
	Clip struct {
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"length"`
		Image       string  `json:"image"`
		Sources     []struct {
			Src  string `json:"src"`
			Type string `json:"type"`
		} `json:"sources"`
	} `json:"clip"`
}

// ParseArchiveJSON разбирает JSON архивного плеера RTVS.
func ParseArchiveJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var a rtvsArchive
	if err := json.Unmarshal([]byte(raw), &a); err != nil {
		return nil, fmt.Errorf("разбор JSON RTVS: %w", err)
	}
	var formats []model.Format
	for i, s := range a.Clip.Sources {
		if s.Src == "" {
			continue
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("rtvs-%d", i),
			URL:      s.Src,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080 - i*100,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки RTVS %s не найдены", id)
	}
	title := a.Clip.Title
	if title == "" {
		title = "RTVS " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: a.Clip.Description,
		Duration:    a.Clip.Duration,
		Thumbnail:   a.Clip.Image,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "rtvs",
		Formats:     formats,
	}, nil
}
