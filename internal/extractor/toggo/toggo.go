// Package toggo — экстрактор TOGGO / Super RTL (Германия) toggo.de (1-to-1 аналог yt_dlp/extractor/toggo.py).
package toggo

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

func (e *Extractor) Name() string { return "toggo" }

func (e *Extractor) Domains() []string {
	return []string{"toggo.de", "www.toggo.de"}
}

var reToggoID = regexp.MustCompile(`/(?:video|folge|clip)/[^/]+-([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reToggoID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reToggoID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID TOGGO из %s", u)
	}
	apiURL := "https://production-n.toggo.de/api/assetstore/vod/asset/" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("TOGGO API: %w", err)
	}
	return ParseAssetJSON(raw, m[1], u.String())
}

type toggoResp struct {
	Data struct {
		ID          string  `json:"id"`
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"duration"`
		Images      struct {
			Thumbnail string `json:"thumbnail"`
		} `json:"images"`
		Manifest struct {
			HLS  string `json:"hls"`
			DASH string `json:"dash"`
		} `json:"manifest"`
	} `json:"data"`
}

// ParseAssetJSON разбирает JSON ассета TOGGO API.
func ParseAssetJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp toggoResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON TOGGO: %w", err)
	}
	d := resp.Data
	id := d.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       d.Title,
		Description: d.Description,
		Duration:    d.Duration,
		Thumbnail:   d.Images.Thumbnail,
		Uploader:    "TOGGO",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "toggo",
	}
	if d.Manifest.HLS != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: d.Manifest.HLS, ManifestURL: d.Manifest.HLS,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if d.Manifest.DASH != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "dash", URL: d.Manifest.DASH, ManifestURL: d.Manifest.DASH,
			Ext: "mp4", Protocol: "http_dash_segments", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки TOGGO %s не найдены", id)
	}
	return info, nil
}
