// Package nzonscreen — экстрактор NZ On Screen (новозеландский киноархив) nzonscreen.com (1-to-1 аналог yt_dlp/extractor/nzonscreen.py).
package nzonscreen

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

func (e *Extractor) Name() string { return "nzonscreen" }

func (e *Extractor) Domains() []string {
	return []string{"nzonscreen.com", "www.nzonscreen.com"}
}

var reNZOSPath = regexp.MustCompile(`/(?:title|interviews)/([a-z0-9-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNZOSPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "nzonscreen"
	if m := reNZOSPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.nzonscreen.com/api/v1/titles/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("NZOnScreen: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type nzosVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	HiResURL    string  `json:"hires"`
	LoResURL    string  `json:"lores"`
}

// ParseVideoJSON разбирает JSON-метаданные NZ On Screen.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v nzosVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON NZOnScreen: %w", err)
	}
	var formats []model.Format
	if v.HiResURL != "" {
		formats = append(formats, model.Format{
			ID:       "nzos-hires",
			URL:      v.HiResURL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if v.LoResURL != "" {
		formats = append(formats, model.Format{
			ID:       "nzos-lores",
			URL:      v.LoResURL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10360,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки NZOnScreen %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "NZ On Screen " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "nzonscreen",
		Formats:     formats,
	}, nil
}
