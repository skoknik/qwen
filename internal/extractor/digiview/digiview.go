// Package digiview — экстрактор DigiView digiview.ro (1-to-1 аналог yt_dlp/extractor/digiview.py).
package digiview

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

func (e *Extractor) Name() string { return "digiview" }

func (e *Extractor) Domains() []string {
	return []string{"digiview.ro", "www.digiview.ro"}
}

var reDigiViewID = regexp.MustCompile(`/video/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDigiViewID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "digiview"
	if m := reDigiViewID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.digiview.ro/api/videos/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("DigiView: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type digiViewVideo struct {
	Title     string  `json:"title"`
	Duration  float64 `json:"duration"`
	Thumbnail string  `json:"thumbnail"`
	HLSURL    string  `json:"hls_url"`
}

// ParseVideoJSON разбирает JSON-метаданные DigiView.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v digiViewVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON DigiView: %w", err)
	}
	if v.HLSURL == "" {
		return nil, fmt.Errorf("поток DigiView %s не найден", id)
	}
	title := v.Title
	if title == "" {
		title = "DigiView " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Duration:   v.Duration,
		Thumbnail:  v.Thumbnail,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "digiview",
		Formats: []model.Format{{
			ID:       "digiview-hls",
			URL:      v.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
