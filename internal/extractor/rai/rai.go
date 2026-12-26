// Package rai — экстрактор RaiPlay / RAI raiplay.it (1-to-1 аналог yt_dlp/extractor/rai.py).
package rai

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

func (e *Extractor) Name() string { return "rai" }

func (e *Extractor) Domains() []string {
	return []string{"raiplay.it", "rai.it", "rainews.it"}
}

var reRaiPath = regexp.MustCompile(`/(?:video|programmi|dirette)/[^/]+.*\.html$`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRaiPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	jsonURL := strings.TrimSuffix(u.String(), ".html") + ".json"
	raw, err := opts.Client.GetContext(ctx, jsonURL, nil)
	if err != nil {
		return nil, fmt.Errorf("RaiPlay JSON API: %w", err)
	}
	return ParseRaiPlayJSON(raw, u.String())
}

type raiPlayJSON struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Video       struct {
		ContentURL string `json:"content_url"`
		Duration   string `json:"duration"`
	} `json:"video"`
	Images struct {
		Landscape string `json:"landscape"`
	} `json:"images"`
}

// ParseRaiPlayJSON разбирает JSON-описание эпизода RaiPlay (<page>.json).
func ParseRaiPlayJSON(data []byte, pageURL string) (*model.VideoInfo, error) {
	var r raiPlayJSON
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON RaiPlay: %w", err)
	}
	if r.Video.ContentURL == "" {
		return nil, fmt.Errorf("content_url RaiPlay %s не найден", r.ID)
	}
	proto := "m3u8"
	if strings.Contains(r.Video.ContentURL, ".mp4") {
		proto = "https"
	}
	return &model.VideoInfo{
		ID:          r.ID,
		Title:       r.Name,
		Description: r.Description,
		Thumbnail:   r.Images.Landscape,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "rai",
		Formats: []model.Format{{
			ID:       "rai-" + proto,
			URL:      r.Video.ContentURL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
