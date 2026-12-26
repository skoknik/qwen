// Package drtuber — экстрактор DrTuber drtuber.com (1-to-1 аналог yt_dlp/extractor/drtuber.py).
package drtuber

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

func (e *Extractor) Name() string { return "drtuber" }

func (e *Extractor) Domains() []string {
	return []string{"drtuber.com", "www.drtuber.com", "m.drtuber.com"}
}

var reDrTuberID = regexp.MustCompile(`/(?:video|embed)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDrTuberID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "drtuber"
	if m := reDrTuberID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.drtuber.com/player_config_json/?vid=%s", url.QueryEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("DrTuber: %w", err)
	}
	return ParseConfigJSON(raw, id, u.String())
}

type drtuberConfig struct {
	Title    string            `json:"title"`
	Duration float64           `json:"duration"`
	Files    map[string]string `json:"files"`
}

// ParseConfigJSON разбирает JSON-конфигурацию плеера DrTuber.
func ParseConfigJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var cfg drtuberConfig
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return nil, fmt.Errorf("разбор JSON DrTuber: %w", err)
	}
	var formats []model.Format
	for k, u := range cfg.Files {
		if strings.TrimSpace(u) == "" {
			continue
		}
		q := 10480
		if strings.Contains(strings.ToLower(k), "hq") || strings.Contains(strings.ToLower(k), "hd") {
			q = 10720
		}
		formats = append(formats, model.Format{
			ID:       "drtuber-" + k,
			URL:      u,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  q,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки DrTuber %s не найдены", id)
	}
	title := strings.TrimSpace(cfg.Title)
	if title == "" {
		title = "DrTuber " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Duration:   cfg.Duration,
		AgeLimit:   18,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "drtuber",
		Formats:    formats,
	}, nil
}
