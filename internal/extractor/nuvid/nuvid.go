// Package nuvid — экстрактор Nuvid nuvid.com (1-to-1 аналог yt_dlp/extractor/nuvid.py).
package nuvid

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

func (e *Extractor) Name() string { return "nuvid" }

func (e *Extractor) Domains() []string {
	return []string{"nuvid.com", "www.nuvid.com", "m.nuvid.com"}
}

var reNuvidID = regexp.MustCompile(`/video/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNuvidID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "nuvid"
	if m := reNuvidID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.nuvid.com/player_config_json/?vid=%s", url.QueryEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Nuvid: %w", err)
	}
	return ParseConfigJSON(raw, id, u.String())
}

type nuvidConfig struct {
	Title    string            `json:"title"`
	Duration float64           `json:"duration"`
	Files    map[string]string `json:"files"`
}

// ParseConfigJSON разбирает JSON-конфигурацию плеера Nuvid.
func ParseConfigJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var cfg nuvidConfig
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return nil, fmt.Errorf("разбор JSON Nuvid: %w", err)
	}
	var formats []model.Format
	for k, u := range cfg.Files {
		if strings.TrimSpace(u) == "" {
			continue
		}
		q := 10480
		if strings.Contains(strings.ToLower(k), "hq") {
			q = 10720
		}
		formats = append(formats, model.Format{
			ID:       "nuvid-" + k,
			URL:      u,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  q,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Nuvid %s не найдены", id)
	}
	title := strings.TrimSpace(cfg.Title)
	if title == "" {
		title = "Nuvid " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Duration:   cfg.Duration,
		AgeLimit:   18,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "nuvid",
		Formats:    formats,
	}, nil
}
