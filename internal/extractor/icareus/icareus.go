// Package icareus — экстрактор Icareus Suite icareus.com (1-to-1 аналог yt_dlp/extractor/icareus.py).
package icareus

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

func (e *Extractor) Name() string { return "icareus" }

func (e *Extractor) Domains() []string {
	return []string{"icareus.com", "suite.icareus.com"}
}

var reIcareusID = regexp.MustCompile(`/web/[^/?#]+/player/embed/vod\?assetId=(\d+)|/asset/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reIcareusID.MatchString(u.Path) || u.Query().Get("assetId") != ""
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("assetId")
	if id == "" {
		id = "icareus"
		if m := reIcareusID.FindStringSubmatch(u.Path); m != nil && m[2] != "" {
			id = m[2]
		}
	}
	apiURL := fmt.Sprintf("https://suite.icareus.com/api/archive?action=getAsset&assetId=%s", url.QueryEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Icareus: %w", err)
	}
	return ParseAssetJSON(raw, id, u.String())
}

type icareusAsset struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hls_url"`
	MP4URL      string  `json:"mp4_url"`
}

// ParseAssetJSON разбирает JSON-ассет Icareus Suite.
func ParseAssetJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var a icareusAsset
	if err := json.Unmarshal([]byte(raw), &a); err != nil {
		return nil, fmt.Errorf("разбор JSON Icareus: %w", err)
	}
	var formats []model.Format
	if a.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "icareus-hls",
			URL:      a.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if a.MP4URL != "" {
		formats = append(formats, model.Format{
			ID:       "icareus-mp4",
			URL:      a.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Icareus %s не найдены", id)
	}
	title := a.Name
	if title == "" {
		title = "Icareus " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: a.Description,
		Duration:    a.Duration,
		Thumbnail:   a.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "icareus",
		Formats:     formats,
	}, nil
}
