// Package hypergryph — экстрактор Monster Siren Records monster-siren.hypergryph.com (1-to-1 аналог yt_dlp/extractor/hypergryph.py).
package hypergryph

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

func (e *Extractor) Name() string { return "hypergryph" }

func (e *Extractor) Domains() []string {
	return []string{"monster-siren.hypergryph.com"}
}

var reHypergryphID = regexp.MustCompile(`/music/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reHypergryphID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "hypergryph"
	if m := reHypergryphID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://monster-siren.hypergryph.com/api/song/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Hypergryph: %w", err)
	}
	return ParseSongJSON(raw, id, u.String())
}

type hypergryphResp struct {
	Data struct {
		CID       string   `json:"cid"`
		Name      string   `json:"name"`
		SourceURL string   `json:"sourceUrl"`
		Artists   []string `json:"artists"`
	} `json:"data"`
}

// ParseSongJSON разбирает JSON API Monster Siren Records.
func ParseSongJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var r hypergryphResp
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		return nil, fmt.Errorf("разбор JSON Hypergryph: %w", err)
	}
	if r.Data.SourceURL == "" {
		return nil, fmt.Errorf("источник аудио Hypergryph %s не найден", id)
	}
	title := r.Data.Name
	if title == "" {
		title = "Monster Siren " + id
	}
	uploader := ""
	if len(r.Data.Artists) > 0 {
		uploader = r.Data.Artists[0]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   uploader,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "hypergryph",
		Formats: []model.Format{{
			ID:       "hypergryph-audio",
			URL:      r.Data.SourceURL,
			Ext:      "wav",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  1411,
		}},
	}, nil
}
